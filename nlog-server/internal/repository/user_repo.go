package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/model"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

// CreateEmailExists 检查邮箱是否已注册（含回收站数据，uk_email 为全表唯一）。
func (r *UserRepo) EmailExists(ctx context.Context, email string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Unscoped().Model(&model.User{}).
		Where("email = ?", email).Count(&n).Error
	return n > 0, err
}

func (r *UserRepo) Create(ctx context.Context, u *model.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) UpdateLastLogin(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Update("last_login_at", time.Now()).Error
}

// ---- refresh_tokens ----

func (r *UserRepo) SaveRefreshToken(ctx context.Context, rt *model.RefreshToken) error {
	return r.db.WithContext(ctx).Create(rt).Error
}

func (r *UserRepo) GetRefreshToken(ctx context.Context, tokenID string) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	err := r.db.WithContext(ctx).Where("token_id = ?", tokenID).First(&rt).Error
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

// GetRefreshTokenByHash 按 SHA-256 哈希反查 refresh token。
func (r *UserRepo) GetRefreshTokenByHash(ctx context.Context, hashHex string) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	err := r.db.WithContext(ctx).Where("token_hash = ?", hashHex).First(&rt).Error
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *UserRepo) DeleteRefreshToken(ctx context.Context, tokenID string) error {
	return r.db.WithContext(ctx).Where("token_id = ?", tokenID).Delete(&model.RefreshToken{}).Error
}

// CleanupExpiredTokens 物理删除过期 refresh token（定时任务）。
func (r *UserRepo) CleanupExpiredTokens(ctx context.Context) (int64, error) {
	res := r.db.WithContext(ctx).Unscoped().
		Where("expires_at < ?", time.Now()).Delete(&model.RefreshToken{})
	return res.RowsAffected, res.Error
}
