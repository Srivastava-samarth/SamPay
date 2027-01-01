package repositories

import (
	"context"
	"time"

	models "github.com/Srivastava-samarth/sampay/database/models"
	"github.com/Srivastava-samarth/sampay/utils"
	"github.com/google/uuid"
)

func (ar *Repository) CreateAccessToken(
	ctx context.Context,
	accessToken *models.AccessToken,
) (*models.AccessToken, error) {
	accessTokenRequest := &models.AccessToken{
		ID:             utils.GenerateUUID(),
		UserID:         accessToken.UserID,
		RefreshTokenID: accessToken.RefreshTokenID,
		TokenHash:      accessToken.TokenHash,
		ExpiresAt:      accessToken.ExpiresAt,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := ar.DB.WithContext(ctx).Create(accessTokenRequest).Error; err != nil {
		return nil, err
	}

	return accessTokenRequest, nil
}

func (ar *Repository) RevokeAccessTokensByRefreshTokenID(
	ctx context.Context,
	refreshTokenID uuid.UUID,
) error {
	now := time.Now()
	return ar.DB.WithContext(ctx).
		Model(&models.AccessToken{}).
		Where("refresh_token_id = ? AND revoked_at IS NULL", refreshTokenID).
		Updates(map[string]interface{}{
			"revoked_at": now,
			"updated_at": now,
		}).Error
}

func (ar *Repository) IsAccessTokenActive(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash string,
) (bool, error) {
	var count int64
	err := ar.DB.WithContext(ctx).
		Model(&models.AccessToken{}).
		Where(
			"user_id = ? AND token_hash = ? AND revoked_at IS NULL AND expires_at > ?",
			userID,
			tokenHash,
			time.Now(),
		).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count == 1, nil
}
