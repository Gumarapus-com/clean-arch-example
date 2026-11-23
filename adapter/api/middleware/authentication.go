package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"clean_arch_starter/adapter/api/presenter"
	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/usecase"
)

type ctxApiKey struct{}

func ApiKeyAuthentication(apiKeyUC usecase.ApiKeyService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apikeyStr := r.Header.Get("X-ApiKey")
			if apikeyStr == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(&presenter.ErrorResponse{
					Message: usecase.ErrAuthenticationFailed.Error(),
				})
				return
			}

			apikey, err := apiKeyUC.Authenticate(context.Background(), apikeyStr)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(&presenter.ErrorResponse{
					Message: err.Error(),
				})
				return
			}

			ctx := context.WithValue(r.Context(), ctxApiKey{}, apikey)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetApiKeyFromContext(ctx context.Context) *domain.ApiKey {
	apikey, _ := ctx.Value(ctxApiKey{}).(*domain.ApiKey)
	return apikey
}
