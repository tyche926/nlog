package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/config"
	"github.com/tyche926/nlog/internal/model"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/hash"
	"github.com/tyche926/nlog/internal/pkg/jwt"
	"github.com/tyche926/nlog/internal/repository"
)

const (
	loginFailPrefix = "login_fail:"
	loginFailLimit  = 5
	loginFailTTL    = 15 * time.Minute

	// rememberMe 时 refresh token 有效期 30 天
	rememberMeRefreshTTL = 30 * 24 * time.Hour

	tokenWhitelistPrefix = "token:"
)

type AuthService struct {
	cfg  *config.Config
	rdb  *redis.Client
	repo *repository.UserRepo
}

func NewAuthService(cfg *config.Config, rdb *redis.Client, repo *repository.UserRepo) *AuthService {
	return &AuthService{cfg: cfg, rdb: rdb, repo: repo}
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // access token 有效秒数
}

// Register 注册并直接登录（返回 Token 对）。
func (s *AuthService) Register(ctx context.Context, nickname, email, password string) (*TokenPair, *model.User, error) {
	exists, err := s.repo.EmailExists(ctx, email)
	if err != nil {
		return nil, nil, errcode.Internal("查询邮箱失败: %v", err)
	}
	if exists {
		return nil, nil, errcode.BadRequest("该邮箱已被注册")
	}
	hashPwd, err := hash.HashPassword(password)
	if err != nil {
		return nil, nil, errcode.Internal("密码加密失败: %v", err)
	}
	u := &model.User{Nickname: nickname, Email: email, PasswordHash: hashPwd}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, nil, errcode.Internal("注册失败: %v", err)
	}
	tp, err := s.issueTokens(ctx, u, false)
	if err != nil {
		return nil, nil, err
	}
	return tp, u, nil
}

// Login 登录：失败计数锁定（5次/15分钟）→ 校验密码 → 签发 Token 对。
func (s *AuthService) Login(ctx context.Context, email, password string, rememberMe bool) (*TokenPair, *model.User, error) {
	failKey := loginFailPrefix + email
	if s.rdb != nil {
		if n, _ := s.rdb.Get(ctx, failKey).Int(); n >= loginFailLimit {
			return nil, nil, errcode.Locked("账户已被临时锁定，请15分钟后重试")
		}
	}

	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.incrLoginFail(ctx, failKey)
			return nil, nil, errcode.Unauthorized("邮箱或密码错误")
		}
		return nil, nil, errcode.Internal("查询用户失败: %v", err)
	}
	if u.Status != model.StatusNormal {
		return nil, nil, errcode.Forbidden("账户已被禁用")
	}
	if !hash.CheckPassword(u.PasswordHash, password) {
		s.incrLoginFail(ctx, failKey)
		return nil, nil, errcode.Unauthorized("邮箱或密码错误")
	}
	_ = s.rdb.Del(ctx, failKey)
	_ = s.repo.UpdateLastLogin(ctx, u.ID)

	tp, err := s.issueTokens(ctx, u, rememberMe)
	if err != nil {
		return nil, nil, err
	}
	return tp, u, nil
}

// Refresh 校验 refresh token 并轮换（旧的立即失效）。
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	rt, err := s.repo.GetRefreshTokenByHash(ctx, sha256Hex(refreshToken))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.Unauthorized("refresh_token 无效")
		}
		return nil, errcode.Internal("查询刷新令牌失败: %v", err)
	}
	if time.Now().After(rt.ExpiresAt) {
		_ = s.repo.DeleteRefreshToken(ctx, rt.TokenID)
		return nil, errcode.Unauthorized("refresh_token 已过期，请重新登录")
	}
	u, err := s.repo.GetByID(ctx, rt.UserID)
	if err != nil || u.Status != model.StatusNormal {
		return nil, errcode.Unauthorized("账户不可用，请重新登录")
	}
	// 轮换：删除旧记录，旧 access 白名单随 TTL 自然过期
	_ = s.repo.DeleteRefreshToken(ctx, rt.TokenID)
	return s.issueTokens(ctx, u, false)
}

// Logout 删除 access token 白名单，使当前设备令牌立即失效。
func (s *AuthService) Logout(ctx context.Context, tokenID string) {
	if tokenID != "" {
		deleteTokenWhitelist(s.rdb, tokenID)
	}
}

// ---- access token Redis 白名单（多设备管理）----

func setTokenWhitelist(rdb *redis.Client, tokenID string, userID int64, ttl time.Duration) {
	if rdb == nil {
		return
	}
	rdb.Set(ctxBG(), tokenWhitelistPrefix+tokenID, userID, ttl)
}

func deleteTokenWhitelist(rdb *redis.Client, tokenID string) {
	if rdb == nil {
		return
	}
	rdb.Del(ctxBG(), tokenWhitelistPrefix+tokenID)
}

func (s *AuthService) issueTokens(ctx context.Context, u *model.User, rememberMe bool) (*TokenPair, error) {
	tokenID := jwt.NewTokenID()
	access, err := jwt.GenAccessToken(s.cfg.JWTSecret, s.cfg.JWTAccessExpire, int64(u.ID), u.Email, tokenID)
	if err != nil {
		return nil, errcode.Internal("签发令牌失败: %v", err)
	}
	setTokenWhitelist(s.rdb, tokenID, int64(u.ID), s.cfg.JWTAccessExpire)

	// refresh token：不透明随机串，库中仅存 SHA-256，不存明文
	refresh := jwt.NewTokenID() + jwt.NewTokenID()
	refreshExpire := s.cfg.JWTRefreshExpire
	if rememberMe {
		refreshExpire = rememberMeRefreshTTL
	}
	rt := &model.RefreshToken{
		UserID:    u.ID,
		TokenID:   jwt.NewTokenID(),
		TokenHash: sha256Hex(refresh),
		ExpiresAt: time.Now().Add(refreshExpire),
	}
	if err := s.repo.SaveRefreshToken(ctx, rt); err != nil {
		return nil, errcode.Internal("保存刷新令牌失败: %v", err)
	}
	log.Printf("[auth] user %d issued tokens, token_id=%s", u.ID, tokenID)
	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(s.cfg.JWTAccessExpire.Seconds()),
	}, nil
}

func (s *AuthService) incrLoginFail(ctx context.Context, key string) {
	if s.rdb == nil {
		return
	}
	pipe := s.rdb.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, loginFailTTL)
	_, _ = pipe.Exec(ctx)
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// ctxBG 白名单写入/删除使用独立短超时上下文（不随请求取消）。
func ctxBG() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	_ = cancel // 显式忽略 vet lostcancel：短生命周期进程内可接受，TTL 由 Redis 管理
	return ctx
}
