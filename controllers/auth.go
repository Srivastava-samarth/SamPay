package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/Srivastava-samarth/sampay/dto"
	"github.com/Srivastava-samarth/sampay/temporal"
	"github.com/Srivastava-samarth/sampay/temporal/workflows"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

func (ac *Controller) Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		var loginRequest *dto.AuthRequest
		if err := c.ShouldBindJSON(&loginRequest); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		response, err := ac.Services.Authentication(ctx, loginRequest)
		if err != nil {
			dto.Fail(
				c,
				http.StatusUnauthorized,
				"AUTHENTICATION_FAILED",
				err.Error(),
			)
			return
		}

		dto.Respond(c, http.StatusOK, response)
	}
}

func (ac *Controller) ForgotPassword() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var request *dto.ForgotPasswordRequest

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
			ID:        "forgot-password-" + uuid.New().String(),
			TaskQueue: temporal.ForgotPasswordTaskQueue,
		}

		_, err := ac.TemporalClient.ExecuteWorkflow(
			ctx,
			workflowOptions,
			workflows.ForgotPasswordWorkflow,
			request,
		)

		if err != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"WORKFLOW_START_FAILED",
				err.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusOK,
			"email sent to the user for reset password",
		)
	}
}

func (ac *Controller) ResetPassword() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var request *dto.ResetPasswordRequest

		if err := c.ShouldBindJSON(&request); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}
		
		err := ac.Services.ResetPassword(ctx, request)
		if err != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"PASSWORD_RESET_FAILED",
				err.Error(),
			)
			return
		}

		dto.Respond(
			c,
			http.StatusOK,
			"Password Reset Successful",
		)
	}
}

func (ac *Controller) RefreshToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var request *dto.RefreshTokenRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			dto.Fail(
				c,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				err.Error(),
			)
			return
		}

		response, errR := ac.Services.RefreshToken(ctx, request)
		if errR != nil {
			dto.Fail(
				c,
				http.StatusInternalServerError,
				"TOKEN_REFRESH_FAILED",
				errR.Error(),
			)
			return
		}
		dto.Respond(
			c,
			http.StatusOK,
			response,
		)
	}
}
