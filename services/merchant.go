package services

import (
	"context"
	"errors"
	"time"

	"github.com/Srivastava-samarth/sampay/constants"
	models "github.com/Srivastava-samarth/sampay/database/models"
	"github.com/Srivastava-samarth/sampay/dto"
	"github.com/Srivastava-samarth/sampay/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (ms *Services) GetMerchantByID(
	ctx context.Context,
	merchantID uuid.UUID,
) (*models.Merchant, error) {
	if merchantID == uuid.Nil {
		return nil, errors.New("merchant_id is required")
	}

	merchant, err := ms.Repo.GetMerchantByID(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	if merchant == nil {
		return nil, errors.New("merchant not found")
	}
	return merchant, nil
}

func (ms *Services) GetMerchants(
	ctx context.Context,
	cursor *string,
	limit int,
) ([]*models.Merchant, *string, bool, error) {
	merchants, nextCursor, hasMore, errM := ms.Repo.GetMerchants(ctx, cursor, limit)
	if errM != nil {
		return nil, nil, false, errM
	}
	return merchants, nextCursor, hasMore, nil
}

func (ms *Services) CreateInitialMerchant(
	ctx context.Context,
	merchantRequest *dto.CreateMerchantOnboardingRequest,
) (*dto.CreateMerchantOnboardingResponse, error) {
	if merchantRequest == nil {
		return nil, errors.New("request can't be empty")
	}

	if merchantRequest.MerchantName == "" {
		return nil, errors.New("merchant name is required")
	}

	if merchantRequest.Email == "" {
		return nil, errors.New("email is required")
	}

	if merchantRequest.MerchantType == "" {
		return nil, errors.New("merchant type is required")
	}

	if merchantRequest.PhoneNumber == "" {
		return nil, errors.New("phone number is required")
	}

	initialMerchantRequest := models.Merchant{
		MerchantName:     merchantRequest.MerchantName,
		Email:            merchantRequest.Email,
		MerchantType:     merchantRequest.MerchantType,
		PhoneNumber:      merchantRequest.PhoneNumber,
		Status:           constants.MerchantStatusPending,
		ComplianceStatus: constants.ComplianceStatusPending,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	initialMerchant, err := ms.Repo.CreateMerchant(ctx, initialMerchantRequest)
	if err != nil {
		return nil, err
	}

	response := &dto.CreateMerchantOnboardingResponse{
		ID:                initialMerchant.ID,
		MerchantReference: initialMerchant.MerchantReference,
		MerchantName:      initialMerchant.MerchantName,
		Email:             initialMerchant.Email,
		MerchantType:      initialMerchant.MerchantType,
		Status:            initialMerchant.Status,
		ComplianceStatus:  initialMerchant.ComplianceStatus,
		CreatedAt:         initialMerchant.CreatedAt,
		UpdatedAt:         initialMerchant.UpdatedAt,
	}

	return response, nil
}

func (ms *Services) UpdateMerchantCompliance(
	ctx context.Context,
	merchantID uuid.UUID,
	complianceResponse *dto.ComplianceCheckResponse,
) (*models.Merchant, error) {
	if merchantID == uuid.Nil {
		return nil, errors.New("merchant_id is required")
	}

	if complianceResponse == nil {
		return nil, errors.New("compliance response is required")
	}

	updatedMerchant, err := ms.Repo.UpdateMerchantCompliance(ctx, merchantID, complianceResponse)
	if err != nil {
		return nil, err
	}
	return updatedMerchant, nil
}

func (ms *Services) ValidateMerchantOnboardingRequest(
	ctx context.Context,
	r *dto.CreateMerchantOnboardingRequest,
) error {
	switch r.MerchantType {
	case "individual":
		if r.Individual == nil {
			return errors.New("individual details are required")
		}

	case "company":
		if r.Company == nil {
			return errors.New("company details are required")
		}
	}

	return nil
}

func (ms *Services) UpdateMerchant(
	ctx context.Context,
	request *dto.UpdateMerchantRequest,
	merchantID uuid.UUID,
) (*models.Merchant, error) {
	if request == nil {
		return nil, errors.New("request can't be empty")
	}

	if merchantID == uuid.Nil {
		return nil, errors.New("merchant_id is required")
	}

	updatedMerchant, errUM := ms.Repo.UpdateMerchant(ctx, request, merchantID)
	if errUM != nil {
		return nil, errUM
	}

	return updatedMerchant, nil
}

func (ms *Services) UpdateMerchantStatus(
	ctx context.Context,
	status *string,
	merchantID uuid.UUID,
) (*models.Merchant, error) {

	var newMerchant *models.Merchant
	if status == nil {
		return nil, errors.New("merchant status is required")
	}

	if !utils.IsValidMerchantStatus(*status) {
		return nil, errors.New("invalid merchant status")
	}

	if merchantID == uuid.Nil {
		return nil, errors.New("merchant_id is required")
	}

	err := ms.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := ms.Repo.WithTx(tx)

		oldMerchant, err := repo.GetMerchantByID(ctx, merchantID)
		if err != nil {
			return err
		}

		if oldMerchant.Status == *status {
			newMerchant = oldMerchant
			return nil
		}

		merchant, err := repo.UpdateMerchantStatus(
			ctx,
			merchantID,
			*status,
		)
		if err != nil {
			return err
		}

		newMerchant = merchant

		merchantUsers, err :=
			repo.GetMerchantUsersByMerchantID(merchantID)

		if err != nil {
			return err
		}

		if len(merchantUsers) == 0 {
			return errors.New("no user linked")
		}

		for _, merchantUser := range merchantUsers {
			_, err := repo.UpdateUserStatus(
				*status,
				merchantUser.UserID,
			)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return newMerchant, nil
}

func (ms *Services) UpdateMerchantKycInfo(
	ctx context.Context,
	request *dto.UpdateMerchantKycRequest,
	merchantID uuid.UUID,
) (*models.Merchant, error) {

	if merchantID == uuid.Nil {
		return nil, errors.New("merchant_id is required")
	}

	if request == nil {
		return nil, errors.New("request can't be empty")
	}

	merchant, err := ms.Repo.GetMerchantByID(ctx, merchantID)
	if err != nil {
		return nil, err
	}

	if merchant.Status != constants.MerchantStatusActive {
		return nil, errors.New("can't update mechant kyc info")
	}

	var (
		complianceResult *dto.ComplianceCheckResponse
	)

	if merchant.MerchantType == constants.MerchantTypeIndividual {

		if request.IndividualUpdate == nil {
			return nil, errors.New("individual update is required")
		}

		complianceIndividualRequest :=
			&dto.IndividualComplianceCheckRequest{
				FirstName:   request.IndividualUpdate.FirstName,
				LastName:    request.IndividualUpdate.LastName,
				DateOfBirth: request.IndividualUpdate.DateOfBirth,
				Email:       merchant.Email,
				Country:     request.IndividualUpdate.Country,
			}

		complianceResult, err = ms.
			PerformIndividualComplianceCheck(
				ctx,
				complianceIndividualRequest,
				merchantID,
			)

	} else {

		if request.CompanyUpdate == nil {
			return nil, errors.New("company update is required")
		}

		complianceCorporateRequest :=
			&dto.CompanyComplianceCheckRequest{
				LegalName:            request.CompanyUpdate.LegalName,
				Email:                merchant.Email,
				RegistrationNumber:   request.CompanyUpdate.RegistrationNumber,
				IncorporationCountry: request.CompanyUpdate.IncorporationCountry,
				TaxID:                request.CompanyUpdate.TaxID,
			}

		complianceResult, err = ms.
			PerformCorporateComplianceCheck(
				ctx,
				complianceCorporateRequest,
				merchantID,
			)
	}

	if err != nil {
		return nil, err
	}

	var updatedMerchant *models.Merchant

	err = ms.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		repo := ms.Repo.WithTx(tx)

		updatedComplianceMerchant, err :=
			repo.UpdateMerchantCompliance(
				ctx,
				merchantID,
				complianceResult,
			)

		if err != nil {
			return err
		}

		var merchantStatus string

		if complianceResult.ComplianceStatus ==
			constants.ComplianceStatusApproved {

			merchantStatus = constants.MerchantStatusActive

		} else {

			merchantStatus = constants.MerchantStatusSuspended
		}

		if updatedComplianceMerchant.Status == merchant.Status {
			updatedMerchant = updatedComplianceMerchant
			return nil
		}

		updatedMerchant, err =
			repo.UpdateMerchantStatus(
				ctx,
				merchantID,
				merchantStatus,
			)

		if err != nil {
			return err
		}

		merchantUsers, err :=
			repo.GetMerchantUsersByMerchantID(
				merchantID,
			)

		if err != nil {
			return err
		}

		if len(merchantUsers) == 0 {
			return errors.New("no user linked to merchant")
		}

		for _, merchantUser := range merchantUsers {

			if _, err :=
				repo.UpdateUserStatus(
					merchantStatus,
					merchantUser.UserID,
				); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return updatedMerchant, nil
}

func (ms *Services) GetMerchantByEmail(
	ctx context.Context,
	email string,
) (*models.Merchant, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}

	merchant, errM := ms.Repo.GetMerchantByEmail(ctx, email)
	if errM != nil {
		return nil, errM
	}

	return merchant, nil
}
