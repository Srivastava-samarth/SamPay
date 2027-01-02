package controllers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/Srivastava-samarth/sampay/constants"
	models "github.com/Srivastava-samarth/sampay/database/models"
	"github.com/Srivastava-samarth/sampay/dto"
	"github.com/Srivastava-samarth/sampay/temporal"
	"github.com/Srivastava-samarth/sampay/temporal/workflows"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

func (mc *Controller) CreateMerchant() gin.HandlerFunc {

	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		var request *dto.CreateMerchantOnboardingRequest

		if err := c.ShouldBindJSON(&request); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		existingMerchant, errEM := mc.Services.GetMerchantByEmail(ctx, request.Email)
		if errEM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"ERROR_FINDING_EXISTING_MERCHANT",
				errEM.Error(),
			)
		}

		if existingMerchant != nil {
			dto.Fail(
				c, http.StatusBadRequest,
				"MERCHANT_ALREADY_EXIST",
				"merchant already exist with same email",
			)
			return
		}

		if errV := mc.Services.ValidateMerchantOnboardingRequest(ctx, request); errV != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				errV.Error(),
			)
			return
		}

		// Create initial merchant here
		merchant, errM := mc.Services.CreateInitialMerchant(
			ctx,
			request,
		)

		if errM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"MERCHANT_CREATION_FAILED",
				errM.Error(),
			)
			return
		}

		workflowOptions := client.StartWorkflowOptions{
			ID:        "merchant-onboarding-" + merchant.ID.String(),
			TaskQueue: temporal.MerchantOnboardingTaskQueue,
		}

		_, errW := mc.TemporalClient.ExecuteWorkflow(
			c.Request.Context(),
			workflowOptions,
			workflows.MerchantONboardingWorkflow,
			request,
			merchant.ID,
		)

		if errW != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"WORKFLOW_START_FAILED",
				errW.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusAccepted,
			merchant,
		)
	}
}

func (mc *Controller) GetMerchantByID() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		merchantID := c.Param("merchant_id")
		if merchantID == "" {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"MERCHANT_ID_NOT_FOUND",
				"Merchant ID not passed in params",
			)
			return
		}

		pasredMerchantId, errPM := uuid.Parse(merchantID)
		if errPM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"PARSING_ERROR",
				errPM.Error(),
			)
			return
		}
		merchant, errM := mc.Services.GetMerchantByID(ctx, pasredMerchantId)
		if errM != nil {
			dto.Fail(
				c,
				http.StatusNotFound,
				"MERCHANT_NOT_FOUND",
				errM.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusOK,
			merchant,
		)
	}
}

func (mc *Controller) GetMerchants() gin.HandlerFunc {
	return func(c *gin.Context) {
		const (
			defaultLimit = 10
			maxLimit     = 100
		)

		limit := defaultLimit
		if limitParam := c.Query("limit"); limitParam != "" {
			parsedLimit, err := strconv.Atoi(limitParam)
			if err != nil || parsedLimit < 1 || parsedLimit > maxLimit {
				dto.Fail(c, http.StatusBadRequest, "INVALID_LIMIT", "limit must be between 1 and 100")
				return
			}
			limit = parsedLimit
		}

		var cursor *string
		if cursorParam := c.Query("cursor"); cursorParam != "" {
			cursor = &cursorParam
		}

		merchants, nextCursor, hasMore, errM := mc.Services.GetMerchants(
			c.Request.Context(),
			cursor,
			limit,
		)
		if errM != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"MERCHANTS_NOT_FOUND",
				errM.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusOK,
			dto.MerchantPaginationResponse{
				Merchants: merchants,
				Cursor:    nextCursor,
				HasMore:   hasMore,
			},
		)
	}
}

func (mc *Controller) ReattemptOnboardingKyc() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request *dto.UpdateKYCRequest
		merchantID := c.Param("merchant_id")
		if merchantID == "" {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"MERCHANT_ID_NOT_FOUND",
				"Merchant ID not passed in params",
			)
			return
		}

		pasredMerchantId, errPM := uuid.Parse(merchantID)
		if errPM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"PARSING_ERROR",
				errPM.Error(),
			)
			return
		}

		if err := c.ShouldBindJSON(&request); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		workflowOptions := client.StartWorkflowOptions{
			ID:        "merchant-update-kyc-" + merchantID,
			TaskQueue: temporal.UpdateKycFlow,
		}

		workflowRun, errW := mc.TemporalClient.ExecuteWorkflow(
			c.Request.Context(),
			workflowOptions,
			workflows.MerchantUpdateKycFlow,
			request,
			pasredMerchantId,
		)

		if errW != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"WORKFLOW_START_FAILED",
				errW.Error(),
			)
			return
		}

		var merchant *models.Merchant

		errM := workflowRun.Get(
			c.Request.Context(),
			&merchant,
		)

		if errM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"FAILED_TO_EXTRACT_MERCHANT",
				errM.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusAccepted,
			merchant,
		)
	}
}

func (mc *Controller) UpdateMerchantInfo() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		var updateMerchantPayload *dto.UpdateMerchantRequest

		if err := c.ShouldBindJSON(&updateMerchantPayload); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		merchantID := c.Param("merchant_id")
		if merchantID == "" {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"MERCHANT_ID_NOT_FOUND",
				"Merchant ID not passed in params",
			)
			return
		}

		pasredMerchantId, errPM := uuid.Parse(merchantID)
		if errPM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"PARSING_ERROR",
				errPM.Error(),
			)
			return
		}

		merchant, errM := mc.Services.GetMerchantByID(ctx, pasredMerchantId)
		if errM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"MERCHANT_NOT_FOUND",
				errM.Error(),
			)
			return
		}

		if merchant.Status != constants.MerchantStatusActive {
			dto.Fail(
				c,
				http.StatusConflict,
				"MERCHANT_NOT_ACTIVE",
				"merchant is not active",
			)
			return
		}

		updatedMerchant, errUM := mc.Services.UpdateMerchant(ctx, updateMerchantPayload, pasredMerchantId)
		if errUM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"MERCHANT_UPDATION_FAILED",
				errUM.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusOK,
			updatedMerchant,
		)
	}
}

func (mc *Controller) UpdateMerchantStatus() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		var request *dto.UpdateMerchantStatusRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		merchantID := c.Param("merchant_id")
		if merchantID == "" {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"MERCHANT_ID_NOT_FOUND",
				"Merchant ID not passed in params",
			)
			return
		}

		pasredMerchantId, errPM := uuid.Parse(merchantID)
		if errPM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"PARSING_ERROR",
				errPM.Error(),
			)
			return
		}

		updatedMerchant, errUM := mc.Services.UpdateMerchantStatus(ctx, &request.Status, pasredMerchantId)
		if errUM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"UPDATION_MERCHANT_FAILED",
				errUM.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusOK,
			updatedMerchant,
		)
	}
}

func (mc *Controller) UpdateMerchantKyc() gin.HandlerFunc {
	return func(c *gin.Context) {
		var updateMerchantPayload *dto.UpdateMerchantKycRequest

		if err := c.ShouldBindJSON(&updateMerchantPayload); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		merchantID := c.Param("merchant_id")
		if merchantID == "" {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"MERCHANT_ID_NOT_FOUND",
				"Merchant ID not passed in params",
			)
			return
		}

		pasredMerchantId, errPM := uuid.Parse(merchantID)
		if errPM != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"PARSING_ERROR",
				errPM.Error(),
			)
			return
		}

		updatedMerchant, errUM := mc.Services.UpdateMerchantKycInfo(
			c.Request.Context(),
			updateMerchantPayload,
			pasredMerchantId,
		)
		if errUM != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"UPDATION_MERCHANT_FAILED",
				errUM.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusOK,
			updatedMerchant,
		)
	}
}
