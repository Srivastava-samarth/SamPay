package repositories

import (
	"context"

	models "github.com/Srivastava-samarth/sampay/database/models"
	"github.com/Srivastava-samarth/sampay/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (pr *Repository) CreatePasswordReset(
	ctx context.Context,
	resetRequest *models.PasswordResetToken,
) (*models.PasswordResetToken, error) {
	resetRequestPayload := &models.PasswordResetToken{
		ID:        utils.GenerateUUID(),
		UserID:    resetRequest.UserID,
		TokenHash: resetRequest.TokenHash,
		ExpiresAt: resetRequest.ExpiresAt,
		CreatedAt: resetRequest.CreatedAt,
	}

	if err := pr.DB.WithContext(ctx).Create(resetRequestPayload).Error; err != nil {
		return nil, err
	}
	return resetRequestPayload, nil
}

func (pr *Repository) UpdatePasswordReset(
	ctx context.Context,
	resetRequest *models.PasswordResetToken,
) (*models.PasswordResetToken, error) {

	result := pr.DB.WithContext(ctx).
		Model(&models.PasswordResetToken{}).
		Where("id = ?", resetRequest.ID).
		Updates(map[string]interface{}{
			"used_at": resetRequest.UsedAt,
		})

	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var updatedResetToken models.PasswordResetToken

	if err := pr.DB.WithContext(ctx).
		Where("id = ?", resetRequest.ID).
		First(&updatedResetToken).Error; err != nil {
		return nil, err
	}

	return &updatedResetToken, nil
}

func (pr *Repository) FindByToken(
	ctx context.Context,
	token string,
) (*models.PasswordResetToken, error) {

	tokenHash := utils.HashToken(token)

	var resetToken models.PasswordResetToken

	err := pr.DB.WithContext(ctx).
		Clauses(clause.Locking{
			Strength: "UPDATE",
		}).
		Where("token_hash = ?", tokenHash).
		First(&resetToken).Error

	if err != nil {
		return nil, err
	}

	return &resetToken, nil
}
