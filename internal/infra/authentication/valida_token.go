package authentication

import (
	"context"
	"fmt"
	"os"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/coreos/go-oidc/v3/oidc"
)

func ValidaToken(token string, ctx context.Context) error {
	url_provider := fmt.Sprintf(
		"http://%s:%s/realms/%s",
		os.Getenv("PROVIDER_HOST"),
		os.Getenv("PROVIDER_PORT"),
		os.Getenv("PROVIDER_NAME"),
	)

	provider, err := oidc.NewProvider(ctx, url_provider)

	if err != nil {
		fmt.Println("err-provider:", err.Error())
		return errs.ErrProviderConnect
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: "campaign_provider"})

	if _, err := verifier.Verify(ctx, token); err != nil {
		fmt.Println("err-verify:", err.Error())
		return errs.ErrProviderVerify
	}

	return nil
}