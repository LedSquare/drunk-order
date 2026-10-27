package usecases

import (
	"context"
	domainErrs "drunk-order/internal/domains/identity/errors"
	"drunk-order/internal/domains/identity/transport/http/dto"
	"drunk-order/internal/domains/identity/usecases/ports/providers/telegram"
	"drunk-order/internal/domains/identity/usecases/ports/repositories"
)

type Auth struct {
	provider telegram.Provider
	userRepo repositories.UserRepository
	authRepo repositories.AuthProviderRepository
}

func NewAuth(p telegram.Provider) *Auth {
	return &Auth{
		provider: p,
	}
}

// Генерация URL для авторизации в telegram
func (a *Auth) GenerateTelegramAuthUrl(ctx context.Context) (string, error) {
	return a.provider.BuildAuthenticateURL(ctx)
}

// HandleTelegramCallback проверяет state, обменивает код на токены,
// проверяет подпись id_token и возвращает подтверждённую идентичность.
func (a *Auth) HandleTelegramCallback(ctx context.Context, tcr *dto.TelegramCallbackRequest) (*dto.TelegramCallbackResponse, error) {
	tu, err := a.provider.GetUserFromClaims(ctx, &telegram.CallbackParams{
		State: tcr.State,
		Code:  tcr.Code,
	})
	if err != nil {
		return nil, domainErrs.New(err, "identity.telegram.callback_check_claims", 400, nil, nil)
	}

	if !a.authRepo.ExistsByProvider(tu.ProviderUserID) {
		// транзакция должна открыться здесь
		a.userRepo.Save()
	}

	return tu, nil
}
