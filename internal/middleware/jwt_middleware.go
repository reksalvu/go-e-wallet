package middleware

import (
	"go-e-wallet/internal/handler"
	pkg_jwt "go-e-wallet/pkg/jwt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(jwtSecret []byte) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			res := handler.Response{
				Code:    http.StatusUnauthorized,
				Success: false,
				Message: "authorization header required",
			}
			handler.WriteResponseBody(ctx, res)
			ctx.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			res := handler.Response{
				Code:    http.StatusUnauthorized,
				Success: false,
				Message: "invalid authorization format",
			}
			handler.WriteResponseBody(ctx, res)
			ctx.Abort()
			return
		}

		tokenStr := parts[1]

		token, err := jwt.ParseWithClaims(tokenStr, &pkg_jwt.CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			res := handler.Response{
				Code:    http.StatusUnauthorized,
				Success: false,
				Message: "invalid or expired token",
			}
			handler.WriteResponseBody(ctx, res)
			ctx.Abort()
			return
		}

		claims, ok := token.Claims.(*pkg_jwt.CustomClaims)
		if !ok {
			res := handler.Response{
				Code:    http.StatusUnauthorized,
				Success: false,
				Message: "invalid claims",
			}
			handler.WriteResponseBody(ctx, res)
			ctx.Abort()
			return
		}

		// Store in context for handlers
		ctx.Set("user", claims)
		ctx.Next()
	}
}
