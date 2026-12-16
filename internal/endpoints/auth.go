package endpoints

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/render"
)

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){

		bearerToken := r.Header.Get("Authorization")

		if bearerToken == "" {
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, map[string]string{"error": "unauthorized"})
			return
		}

		token := strings.Replace(bearerToken, "Bearer ", "", 1)

		provider, err := oidc.NewProvider(r.Context(), "http://localhost:7080/realms/campaign_provider")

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

		next.ServeHTTP(w, r)
	})
}