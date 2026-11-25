package handlers

import (
	"encoding/json"
	"net/http"

	"drunk-order/internal/domains/identity/transport/http/dto"
	"drunk-order/internal/domains/identity/usecases"
	"drunk-order/pkg/respond"
)

type AuthHandler struct {
	utils  *SharedDeps
	authUC *usecases.Auth
}

func NewAuthHandler(sd *SharedDeps, authUC *usecases.Auth) *AuthHandler {
	return &AuthHandler{
		utils:  sd,
		authUC: authUC,
	}
}

func (h *AuthHandler) GenerateTelegramAuthUrl(w http.ResponseWriter, r *http.Request) {
	url, err := h.authUC.GenerateTelegramAuthUrl(r.Context())
	if err != nil {
		h.utils.errWriter.WriteError(w, err)
		return
	}

	respond.Map(w, http.StatusOK, respond.M{"url": url})
}

func (h *AuthHandler) TelegramCallback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	// Пользователь отказал или telegram вернул ошибку вместо кода.
	if tgErr := query.Get("error"); tgErr != "" {
		respond.Map(w, http.StatusBadRequest, respond.M{
			"message":     tgErr,
			"description": query.Get("error_description"),
		})
		return
	}

	tr := &dto.TelegramCallbackRequest{
		Code:  query.Get("code"),
		State: query.Get("state"),
	}
	if err := h.utils.validator.Struct(tr); err != nil {
		h.utils.validationErrWriter.WriteValidationError(w, err)
		return
	}

	_, err := h.authUC.HandleTelegramCallback(
		r.Context(),
		tr,
	)
	if err != nil {
		h.utils.errWriter.WriteError(w, err)
		return
	}

	respond.JSON(w, http.StatusOK, nil)
}

func (h *AuthHandler) Registration(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.errWriter.WriteError(w, err)
		return
	}

	if err := h.utils.validator.Struct(req); err != nil {
		h.utils.validationErrWriter.WriteValidationError(w, err)
		return
	}

	user, err := h.authUC.Registration(r.Context(), &req)
	if err != nil {
		h.utils.errWriter.WriteError(w, err)
		return
	}

	respond.JSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) VerifyCode(w http.ResponseWriter, r *http.Request) {
	var req *dto.VerifyCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.errWriter.WriteError(w, err)
		return
	}

	if err := h.utils.validator.Struct(req); err != nil {
		h.utils.validationErrWriter.WriteValidationError(w, err)
		return
	}

	_, err := h.authUC.VerifyCode(r.Context(), req)
	if err != nil {
		h.utils.errWriter.WriteError(w, err)
		return
	}

	respond.NoContent(w)
}
