package endpoints

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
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

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){

		bearerToken := r.Header.Get("Authorization")

		if bearerToken == "" {
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, map[string]string{"error": "unauthorized"})
			return
		}

		token := strings.Replace(bearerToken, "Bearer ", "", 1)

		url_provider := fmt.Sprintf(
			"http://%s:%s/realms/%s",
			os.Getenv("PROVIDER_HOST"),
			os.Getenv("PROVIDER_PORT"),
			os.Getenv("PROVIDER_NAME"),
		)

		provider, err := oidc.NewProvider(r.Context(), url_provider)

		if err != nil {
			fmt.Println("err-provider:", err.Error())
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "error to connect the provider"})
			return
		}

		verifier := provider.Verifier(&oidc.Config{ClientID: "campaign_provider"})

		if _, err := verifier.Verify(r.Context(), token); err != nil {
			fmt.Println("err-verify:", err.Error())
			render.Status(r, http.StatusForbidden)
			render.JSON(w, r, map[string]string{"error": "forbidden"})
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