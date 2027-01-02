package repositories

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	models "github.com/Srivastava-samarth/sampay/database/models"
	"github.com/Srivastava-samarth/sampay/dto"
	"github.com/Srivastava-samarth/sampay/utils"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (mp *Repository) CreateMerchant(
	ctx context.Context,
	request models.Merchant,
) (*models.Merchant, error) {
	merchant := &models.Merchant{
		ID:                utils.GenerateUUID(),
		MerchantReference: utils.GenerateMerchantReference(),
		MerchantName:      request.MerchantName,
		Email:             request.Email,
		Status:            request.Status,
		PhoneNumber:       request.PhoneNumber,
		MerchantType:      request.MerchantType,
		ComplianceStatus:  request.ComplianceStatus,
		CreatedAt:         request.CreatedAt,
		UpdatedAt:         request.UpdatedAt,
	}
	err := mp.DB.WithContext(ctx).Create(merchant).Error
	if err != nil {
		return nil, err
	}
	return merchant, nil
}

func (mp *Repository) GetMerchantByID(
	ctx context.Context,
	merchantID uuid.UUID,
) (*models.Merchant, error) {
	var merchant *models.Merchant
	err := mp.DB.WithContext(ctx).Where(
		"id = ?",
		merchantID).
		First(&merchant).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return merchant, nil
}

func (mp *Repository) GetMerchants(
	ctx context.Context,
	cursor *string,
	limit int,
) ([]*models.Merchant, *string, bool, error) {
	var merchants []*models.Merchant
	query := mp.DB.WithContext(ctx).Model(&models.Merchant{})

	if cursor != nil {
		if !strings.HasPrefix(*cursor, "cur-") {
			return nil, nil, false, errors.New("invalid cursor")
		}

		cursorBytes, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(*cursor, "cur-"))
		if err != nil || len(cursorBytes) != 16 {
			return nil, nil, false, errors.New("invalid cursor")
		}
		cursorID, err := uuid.FromBytes(cursorBytes)
		if err != nil || cursorID == uuid.Nil {
			return nil, nil, false, errors.New("invalid cursor")
		}

		var cursorMerchant models.Merchant
		if err := mp.DB.WithContext(ctx).
			Select("id", "created_at").
			Where("id = ?", cursorID).
			First(&cursorMerchant).Error; err != nil {
			return nil, nil, false, errors.New("invalid cursor")
		}

		query = query.Where(
			"(created_at < ?) OR (created_at = ? AND id < ?)",
			cursorMerchant.CreatedAt,
			cursorMerchant.CreatedAt,
			cursorMerchant.ID,
		)
	}

	if err := query.
		Order("created_at DESC, id DESC").
		Limit(limit + 1).
		Find(&merchants).Error; err != nil {
		return nil, nil, false, err
	}

	hasMore := len(merchants) > limit
	if hasMore {
		merchants = merchants[:limit]
	}

	var nextCursor *string
	if hasMore && len(merchants) > 0 {
		lastMerchant := merchants[len(merchants)-1]
		nextCursorValue := "cur-" + base64.RawURLEncoding.EncodeToString(lastMerchant.ID[:])
		nextCursor = &nextCursorValue
	}

	return merchants, nextCursor, hasMore, nil
}

func (mp *Repository) UpdateMerchantCompliance(
	ctx context.Context,
	merchantID uuid.UUID,
	complianceResponse *dto.ComplianceCheckResponse,
) (*models.Merchant, error) {

	var merchant models.Merchant

	err := mp.DB.WithContext(ctx).Where("id = ?", merchantID).First(&merchant).Error
	if err != nil {
		return nil, err
	}

	kycJSON, err := json.Marshal(complianceResponse.KYC)
	if err != nil {
		return nil, err
	}

	complianceDetails, errCD := json.Marshal(complianceResponse.ComplianceDetails)
	if errCD != nil {
		return nil, errCD
	}

	merchant.ComplianceDate = &complianceResponse.ComplianceDate
	merchant.ComplianceStatus = complianceResponse.ComplianceStatus
	merchant.ComplianceReason = complianceResponse.ComplianceReason
	merchant.KYC = datatypes.JSON(kycJSON)
	merchant.KYCDate = &complianceResponse.KYCDate
	merchant.UpdatedAt = time.Now()
	merchant.ComplianceDetails = datatypes.JSON(complianceDetails)
	merchant.Country = complianceResponse.Country

	if err := mp.DB.WithContext(ctx).Save(&merchant).Error; err != nil {
		return nil, err
	}

	return &merchant, nil
}

func (mp *Repository) UpdateMerchantStatus(
	ctx context.Context,
	merchantID uuid.UUID,
	status string,
) (*models.Merchant, error) {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	err := mp.DB.WithContext(ctx).
		Model(&models.Merchant{}).
		Where("id = ?", merchantID).
		Updates(updates).Error

	if err != nil {
		return nil, err
	}

	var merchant *models.Merchant
	errM := mp.DB.WithContext(ctx).Where("id = ?", merchantID).First(&merchant).Error
	if errM != nil {
		return nil, errM
	}

	return merchant, nil
}

func (mp *Repository) UpdateMerchant(
	ctx context.Context,
	request *dto.UpdateMerchantRequest,
	merchantID uuid.UUID,
) (*models.Merchant, error) {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if request.MerchantName != "" {
		updates["merchant_name"] = request.MerchantName
	}

	if request.PhoneNumber != "" {
		updates["phone_number"] = request.PhoneNumber
	}

	err := mp.DB.WithContext(ctx).
		Model(&models.Merchant{}).
		Where("id = ?", merchantID).
		Updates(updates).Error

	if err != nil {
		return nil, err
	}

	var merchant *models.Merchant
	if err := mp.DB.WithContext(ctx).
		Where("id = ?", merchantID).
		First(&merchant).
		Error; err != nil {
		return nil, err
	}

	return merchant, nil
}

func (mp *Repository) GetMerchantByEmail(
	ctx context.Context,
	email string,
) (*models.Merchant, error) {
	var merchant *models.Merchant
	err := mp.DB.WithContext(ctx).
		Where("email = ?", email).
		First(&merchant).
		Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return merchant, nil
}
