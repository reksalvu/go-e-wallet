package handler

import (
	"encoding/json"
	"errors"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Response struct {
	Code    int         `json:"code"`
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func WriteResponseBody(ctx *gin.Context, res Response) {
	ctx.JSON(res.Code, res)
}

func WriteError(ctx *gin.Context, err error) {
	res := Response{
		Code:    http.StatusInternalServerError,
		Success: false,
		Message: "internal server error",
	}

	var domainErr *domain.Error
	var serviceErr *service.Error
	var ve validator.ValidationErrors
	var typeErr *json.UnmarshalTypeError

	if errors.As(err, &domainErr) {
		switch domainErr.Code {
		case "user_not_found":
			res.Code = http.StatusNotFound
			res.Message = domainErr.Message
		case "email_exists":
			res.Code = http.StatusConflict
			res.Message = domainErr.Message
		case "wallet_not_found":
			res.Code = http.StatusNotFound
			res.Message = domainErr.Message
		case "transaction_not_found":
			res.Code = http.StatusNotFound
			res.Message = domainErr.Message
		}
	} else if errors.As(err, &serviceErr) {
		switch serviceErr.Code {
		case "insufficient_balance":
			res.Code = http.StatusPaymentRequired
			res.Message = serviceErr.Message
		case "receiver_not_found":
			res.Code = http.StatusPaymentRequired
			res.Message = serviceErr.Message
		case "wrong_email_password":
			res.Code = http.StatusUnauthorized
			res.Message = serviceErr.Message
		case "tx_already_processed":
			res.Code = http.StatusConflict
			res.Message = serviceErr.Message
		case "transfer_self":
			res.Code = http.StatusConflict
			res.Message = serviceErr.Message
		}
	} else if errors.As(err, &ve) {
		res.Code = http.StatusBadRequest
		res.Message = "bad request"

		out := make(map[string]string)
		for _, fe := range ve {
			switch fe.Tag() {
			case "required":
				out[strings.ToLower(fe.Field())] = "this field is required"
			case "email":
				out[strings.ToLower(fe.Field())] = "invalid email format"
			case "oneof":
				out[strings.ToLower(fe.Field())] = "this field only accept (" + strings.Join(strings.Split(fe.Param(), " "), ",") + ")"
			}
		}
		res.Data = out
	} else if errors.As(err, &typeErr) {
		res.Code = http.StatusBadRequest
		res.Message = "bad request"

		out := map[string]string{
			typeErr.Field: "this field type should be " + typeErr.Type.String(),
		}
		res.Data = out
	} else {
		res.Data = err.Error()
	}

	WriteResponseBody(ctx, res)
}
