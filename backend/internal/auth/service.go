package auth

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"
	"log/slog"
	"net/mail"
	"safar/internal/platform/config"
	"safar/internal/platform/crypto"
	"safar/internal/staff"
	"strings"
	"unicode/utf8"
)

type Service struct {
	Repo   *Repository
	Config config.Config
}

func Validate(email, name, password string) bool {
	a, e := mail.ParseAddress(email)
	return e == nil && a.Address == email && len(email) <= 254 && utf8.RuneCountInString(strings.TrimSpace(name)) >= 2 && utf8.RuneCountInString(name) <= 100 && len(password) >= 12 && len(password) <= 128
}
func (s *Service) Register(ctx context.Context, email, name, password string, personal, ai bool) (Account, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !personal || !Validate(email, name, password) {
		return Account{}, errors.New("invalid_registration")
	}
	return s.Repo.Create(ctx, email, strings.TrimSpace(name), crypto.Password(password), ai)
}
func (s *Service) Login(ctx context.Context, email, password, code string) (Account, error) {
	a, e := s.Repo.ByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if e != nil || !crypto.Verify(password, a.Hash) {
		return Account{}, ErrInvalid
	}
	if a.Role != staff.Applicant && !s.Config.DemoDisable2FA {
		if a.TOTP == "" || !totp.Validate(code, a.TOTP) {
			return Account{}, errors.New("totp_required")
		}
	}
	return a, nil
}
func (s *Service) Forgot(ctx context.Context, email, locale string) error {
	a, e := s.Repo.ByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(e, pgx.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if locale != "ru" && locale != "en" && locale != "ar" {
		locale = "ru"
	}
	token := crypto.Token()
	if e = s.Repo.RequestReset(ctx, a.ID, crypto.HashToken(token)); e != nil {
		return e
	}
	slog.Info("demo_password_reset", "recipient", a.Email, "url", s.Config.WebOrigin+"/"+locale+"/reset?token="+token)
	return nil
}
