package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/model"
	"github.com/tyche926/nlog/internal/pkg/errcode"
)

const (
	APITokenPrefix       = "nlog_" // 明文 token 固定前缀，便于识别与误配置排查
	apiTokenRandomBytes  = 32
	apiTokenNameMaxRunes = 64
	apiTokenMaxDays      = 30
)

// TokenService 用户级 API Token：供 MCP 端点鉴权。
// 明文仅创建时返回一次，库中只存 sha256 hex（复用 auth_service 的 sha256Hex）。
type TokenService struct{ db *gorm.DB }

func NewTokenService(db *gorm.DB) *TokenService { return &TokenService{db: db} }

// CreateToken 创建 API Token，返回一次性明文 token 与记录。
func (s *TokenService) CreateToken(ctx context.Context, userID uint64, name string, expiresInDays int) (string, *model.ApiToken, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", nil, errcode.BadRequest("token 名称不能为空")
	}
	if r := []rune(name); len(r) > apiTokenNameMaxRunes {
		return "", nil, errcode.BadRequest("token 名称不能超过%d个字符", apiTokenNameMaxRunes)
	}
	if expiresInDays < 1 || expiresInDays > apiTokenMaxDays {
		return "", nil, errcode.BadRequest("有效期须在 1-%d 天之间", apiTokenMaxDays)
	}
	raw := make([]byte, apiTokenRandomBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, errcode.Internal("生成令牌失败: %v", err)
	}
	plaintext := APITokenPrefix + hex.EncodeToString(raw)
	t := &model.ApiToken{
		UserID:    userID,
		Name:      name,
		TokenHash: sha256Hex(plaintext),
		ExpiresAt: time.Now().AddDate(0, 0, expiresInDays),
	}
	if err := s.db.WithContext(ctx).Create(t).Error; err != nil {
		return "", nil, errcode.Internal("保存令牌失败: %v", err)
	}
	return plaintext, t, nil
}

// ListTokens 列出当前用户的 API Token（model 层已对 token_hash 做 json:"-"）。
func (s *TokenService) ListTokens(ctx context.Context, userID uint64) ([]model.ApiToken, error) {
	var list []model.ApiToken
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Find(&list).Error
	if err != nil {
		return nil, errcode.Internal("查询令牌列表失败: %v", err)
	}
	return list, nil
}

// DeleteToken 删除自己的 API Token（只能删 user_id 匹配的记录）。
func (s *TokenService) DeleteToken(ctx context.Context, userID, id uint64) error {
	res := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, id).
		Delete(&model.ApiToken{})
	if res.Error != nil {
		return errcode.Internal("删除令牌失败: %v", res.Error)
	}
	if res.RowsAffected == 0 {
		return errcode.NotFound("令牌不存在")
	}
	return nil
}

// TouchLastUsed 刷新最后使用时间（鉴权热路径，失败不阻断请求）。
func (s *TokenService) TouchLastUsed(ctx context.Context, tokenHash string) {
	s.db.WithContext(ctx).Model(&model.ApiToken{}).
		Where("token_hash = ?", tokenHash).
		UpdateColumn("last_used_at", gorm.Expr("NOW()"))
}

// GetValidUserIDByToken 校验明文 token（哈希查找 + 过期时间），返回所属用户 ID。
func (s *TokenService) GetValidUserIDByToken(ctx context.Context, plaintext string) (uint64, error) {
	var t model.ApiToken
	err := s.db.WithContext(ctx).
		Where("token_hash = ?", sha256Hex(plaintext)).
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errcode.Unauthorized("API Token 无效")
		}
		return 0, errcode.Internal("校验令牌失败: %v", err)
	}
	if time.Now().After(t.ExpiresAt) {
		return 0, errcode.Unauthorized("API Token 已过期")
	}
	return t.UserID, nil
}
