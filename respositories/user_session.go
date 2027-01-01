package repositories

import (
	"context"
	"time"

	models "github.com/Srivastava-samarth/sampay/database/models"
	"github.com/Srivastava-samarth/sampay/utils"
	"gorm.io/gorm/clause"
)

func (ar *Repository) CreateUserSession(
	ctx context.Context,
	oauth *models.UserSession,
) (*models.UserSession, error) {
	userSessionRequest := &models.UserSession{
		ID:               utils.GenerateUUID(),
		UserID:           oauth.UserID,
		RefreshTokenHash: oauth.RefreshTokenHash,
		ExpiresAt:        oauth.ExpiresAt,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := ar.DB.WithContext(ctx).Create(userSessionRequest).Error; err != nil {
		return nil, err
	}
	return userSessionRequest, nil
}

func (ar *Repository) GetUserSessionByRefreshTokenHash(
	ctx context.Context,
	refreshTokenHash string,
) (*models.UserSession, error) {
	var userSession *models.UserSession
	err := ar.DB.WithContext(ctx).
		Clauses(clause.Locking{
			Strength: "UPDATE",
		}).
		Where("refresh_token_hash = ?", refreshTokenHash).
		First(&userSession).Error

	if err != nil {
		return nil, err
	}
	return userSession, nil
}
