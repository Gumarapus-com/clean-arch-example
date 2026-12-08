package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"clean_arch_starter/adapter/api_nethttp/middleware"
	"clean_arch_starter/internal/usecase"
)

func GetProfileHandler(uc usecase.UserService) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			apikey := middleware.GetApiKeyFromContext(r.Context())

			ctx := context.Background()
			user, err := uc.GetUserById(ctx, apikey.UserID)

			if err != nil {
				fromDomainError(w, err)
			}

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(&user)
		},
	)
}
