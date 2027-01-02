package activities

import (
	"context"

	models "github.com/Srivastava-samarth/sampay/database/models"
	"github.com/Srivastava-samarth/sampay/dto"
	"github.com/Srivastava-samarth/sampay/services"
	"github.com/google/uuid"
)

func (a *Registry) CreateUser(
	ctx context.Context,
	request *dto.CreateUserRequest,
) (*services.CreatedUserResult, error) {
	return a.Services.CreateUser(request)
}

func (a *Registry) CreateMerchantUser(
	ctx context.Context,
	request *dto.CreateMerchantUserRequest,
) (*dto.CreateMerchantUserResponse, error) {
	return a.Services.CreateMerchantUser(
		request,
	)
}

func (a *Registry) GetMerchantById(
	ctx context.Context,
	merchantID uuid.UUID,
) (*models.Merchant, error) {
	return a.Repo.GetMerchantByID(ctx, merchantID)
}

func (a *Registry) SendUserWelcomeEmail(
	ctx context.Context,
	name string,
	email string,
	merchantName string,
	role string,
	temporaryPassword string,
) error {

	return a.NotificationService.SendUserOnboardingEmail(
		name,
		email,
		merchantName,
		role,
		temporaryPassword,
	)
}
