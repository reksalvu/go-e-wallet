package handler

import (
	"go-e-wallet/internal/service"
	pkg_jwt "go-e-wallet/pkg/jwt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
	}
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	var req AuthRegisterRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	input := service.AuthRegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	user, err := h.AuthService.Register(ctx, input)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	data := AuthRegisterResponse{
		UserID: user.ID,
		Email:  user.Email,
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "success register",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var req AuthLoginRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	input := service.AuthLoginInput{
		Email:    req.Email,
		Password: req.Password,
	}

	token, err := h.AuthService.Login(ctx, input)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	data := AuthLoginResponse{
		AccessToken: string(token),
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "success login",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}

func (h *AuthHandler) GetProfile(ctx *gin.Context) {
	claims := ctx.MustGet("user").(*pkg_jwt.CustomClaims)

	user, err := h.AuthService.GetProfile(ctx, claims.UserID)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	data := AuthGetProfileReposnse{
		UserID: user.ID,
		Name:   user.Name,
		Email:  user.Email,
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "ok",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}
