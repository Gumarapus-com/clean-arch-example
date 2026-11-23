package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"clean_arch_starter/adapter/api/middleware"
	"clean_arch_starter/internal/usecase"
)

func GetProfileHandler(uc usecase.UserService) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			apikey := middleware.GetApiKeyFromContext(r.Context())
			if apikey == nil {
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(ErrLoginFailed)
				return
			}

			ctx := context.Background()
			user, err := uc.GetUserById(ctx, apikey.UserID)

			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
			} else {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(&user)
			}
		},
	)
}
