package endpoints

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/authentication"
	"github.com/dgrijalva/jwt-go"
	"github.com/go-chi/render"
)

type contextKey string

const (
	userIDKey contextKey = "user_id"
)

func ContextWithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey).(string)
	return userID, ok
}

type ValidaTokenFunc func(token string, ctx context.Context) error
var ValidaToken ValidaTokenFunc = authentication.ValidaToken

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){

		bearerToken := r.Header.Get("Authorization")

		if bearerToken == "" {
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, map[string]string{"error": "unauthorized"})
			return
		}

		token := strings.Replace(bearerToken, "Bearer ", "", 1)

		if err := ValidaToken(token, r.Context()); err != nil {
			if (errors.Is(err, errs.ErrProviderConnect)) {
				render.Status(r, http.StatusInternalServerError)
			} else {
				render.Status(r, http.StatusForbidden)
			}

			render.JSON(w, r, map[string]string{"error": err.Error()})
			return
		}

		// Faz o parse do token string para o JWT
		tokenJWT, _ := jwt.Parse(token, nil)
		// Obtem as claims como um map
		claims := tokenJWT.Claims.(jwt.MapClaims)

		fmt.Println("claims:", claims["sub"])

		// Cria uma nova variavel no contexto da requisição
		ctx := ContextWithUserID(r.Context(), claims["sub"].(string))

		// Chama o proximo middleware passando o novo contexto da requisição
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}