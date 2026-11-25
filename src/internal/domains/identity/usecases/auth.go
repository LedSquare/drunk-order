package usecases

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"uuid"

	domainErrs "drunk-order/internal/domains/identity/errors"
	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/models/vo"
	"drunk-order/internal/domains/identity/transport/http/dto"
	"drunk-order/internal/domains/identity/usecases/ports/providers/telegram"
	"drunk-order/internal/domains/identity/usecases/ports/providers/verifycode"
	"drunk-order/internal/domains/identity/usecases/ports/repositories"
	"drunk-order/pkg/db"
)

type Auth struct {
	provider    telegram.Provider
	userRepo    repositories.UserRepository
	authRepo    repositories.AuthProviderRepository
	uow         db.UnitOfWork
	verifycoder verifycode.Verifier
	deps        *Deps
}

func NewAuth(
	p telegram.Provider,
	ur repositories.UserRepository,
	apr repositories.AuthProviderRepository,
	uow db.UnitOfWork,
	vc verifycode.Verifier,
	deps *Deps,
) *Auth {
	return &Auth{
		provider:    p,
		userRepo:    ur,
		authRepo:    apr,
		uow:         uow,
		verifycoder: vc,
		deps:        deps,
	}
}

// Генерация URL для авторизации в telegram
func (a *Auth) GenerateTelegramAuthUrl(ctx context.Context) (string, error) {
	return a.provider.BuildAuthenticateURL(ctx)
}

// HandleTelegramCallback проверяет state и подпись id_token, затем в одной
// транзакции находит или создаёт пользователя вместе с привязкой провайдера.
func (a *Auth) HandleTelegramCallback(
	ctx context.Context,
	tcr *dto.TelegramCallbackRequest,
) (*dto.TelegramCallbackResponse, error) {
	tu, err := a.provider.GetUserFromClaims(ctx, &telegram.CallbackParams{
		State: tcr.State,
		Code:  tcr.Code,
	})
	if err != nil {
		return nil, domainErrs.New(err, "identity.telegram.callback_check_claims", 400, nil, nil)
	}

	var userID string

	// Чтение и запись — в одной транзакции: иначе между проверкой
	// и вставкой остаётся окно, в котором создаётся второй пользователь.
	err = a.uow.Do(ctx, func(ctx context.Context) error {
		existing, err := a.authRepo.FindByProviderUserID(ctx, tu.ProviderUserID)
		if err != nil {
			return fmt.Errorf("find auth provider: %w", err)
		}

		if existing != nil {
			userID = existing.UserID
			return nil
		}

		phone, err := vo.NewPhone(tu.Phone)
		if err != nil {
			return domainErrs.New(err, "identity.auth.phone_invalid", 400, nil, nil)
		}

		saved, err := a.userRepo.Save(ctx, &models.User{
			ID:    uuid.NewV7().String(),
			Name:  vo.New(vo.Name(tu.Name)),
			Role:  models.RoleUser,
			Phone: vo.New(phone),
		})
		if err != nil {
			return fmt.Errorf("save user: %w", err)
		}

		_, err = a.authRepo.Save(ctx, &models.AuthProvider{
			ID:             uuid.NewV7().String(),
			UserID:         saved.ID,
			Provider:       models.ProviderTelegram,
			ProviderUserID: tu.ProviderUserID,
		})
		if err != nil {
			return fmt.Errorf("save auth provider: %w", err)
		}

		userID = saved.ID

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &dto.TelegramCallbackResponse{UserID: userID}, nil
}

func (a *Auth) Registration(ctx context.Context, r *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	emailVO, err := vo.NewEmailVO(r.Email)
	if err != nil {
		return nil, domainErrs.New(err, "identity.email.is_invalid", 400, nil, nil)
	}

	exists, err := a.userRepo.EmailIsVerified(ctx, emailVO)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domainErrs.New(err, "identity.email.already_taken", 409, nil, nil)
	}

	passVO, err := vo.NewPasswordHash(r.Pass)
	if err != nil {
		return nil, err
	}

	user, err := a.userRepo.FindByEmail(ctx, emailVO)
	if err != nil {
		return nil, err
	}
	if user == nil {
		user = &models.User{ID: uuid.NewV7().String()}
	}

	user.Name = vo.New(vo.Name(r.Name))
	user.Role = models.RoleUser
	user.Email = vo.New(emailVO)
	user.PasswordHash = vo.New(*passVO)

	user, err = a.userRepo.Save(ctx, user)
	if err != nil {
		return nil, err
	}

	code := a.verifycoder.Generate()
	err = a.verifycoder.Send(code, user.ID)
	if err != nil {
		return nil, err
	}

	resp := &dto.RegisterResponse{UserID: user.ID}
	if a.deps.Cfg.App.Debug {
		resp.Code = code
	}

	return resp, nil
}

func (a *Auth) VerifyCode(ctx context.Context, r *dto.VerifyCodeRequest) (*dto.VerifyCodeResponse, error) {
	user, err := a.userRepo.FindByID(ctx, r.UserID)
	if user == nil {
		return nil, domainErrs.New(err, "identity.user.not_found", http.StatusNotFound, nil, nil)
	}
	if err != nil {
		return nil, err
	}

	if err := a.uow.Do(ctx, func(ctx context.Context) error {
		if err = a.verifycoder.Verify(r.Code, r.UserID); err != nil {
			return err
		}

		user.VerifiedAt = time.Now()
		user, err = a.userRepo.Save(ctx, user)
		if err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &dto.VerifyCodeResponse{}, nil
}
