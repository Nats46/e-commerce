package user

import (
	"e-com/internal/utilities"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

type UserService interface {
	Register(req *RegisterRequest) error
	GetByEmail(email string) (*User, error)
	GetById(id uuid.UUID) (*User, error)
	Login(req *LoginRequest) (*LoginResponse, error)
	Refresh(req *RefreshRequest) (*TokenResponse, error)
	Logout(req *RefreshRequest) error
}

type Service struct {
	repo RepositoryInterface
}

func NewUserService(db *gorm.DB) UserService {
	return &Service{
		repo: NewRepository(db),
	}
}

func (s *Service) Register(req *RegisterRequest) error {
	if utilities.IsEmpty(&req.Email) {
		return errors.New("email is required")
	}

	if utilities.IsEmpty(&req.Password) {
		return errors.New("password is required")
	}

	if utilities.IsEmpty(&req.Name) {
		return errors.New("name is required")
	}

	if _, err := s.repo.FindByEmail(req.Email); err == nil {
		return errors.New("email is already registered")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hashedPassword, err := utilities.HashPassword(req.Password)
	if err != nil {
		return err
	}

	return s.repo.CreateUser(&User{
		Id:       uuid.New(),
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		IsSales:  req.IsSales,
		IsAdmin:  req.IsAdmin,
	})
}

func (s *Service) GetByEmail(email string) (*User, error) {
	return s.repo.FindByEmail(email)
}

func (s *Service) GetById(id uuid.UUID) (*User, error) {
	return s.repo.GetUserById(id)
}

func (s *Service) Login(req *LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		slog.Warn("login failed", "email", req.Email, "reason", "unknown email")
		return nil, ErrInvalidCredentials
	}

	if !utilities.CheckPassword(user.Password, req.Password) {
		slog.Warn("login failed", "email", req.Email, "reason", "wrong password")
		return nil, ErrInvalidCredentials
	}

	tokens, err := s.issueTokenPair(user.Id)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Id:            user.Id,
		Email:         user.Email,
		Name:          user.Name,
		TokenResponse: *tokens,
	}, nil
}

func (s *Service) Refresh(req *RefreshRequest) (*TokenResponse, error) {
	stored, err := s.repo.FindRefreshTokenByHash(utilities.HashToken(req.RefreshToken))
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	if stored.RevokedAt != nil {
		// A revoked token was presented: possible theft.
		// Revoke every active refresh token for this user.
		_ = s.repo.RevokeAllRefreshTokensForUser(stored.UserId)
		slog.Error("revoked refresh token reuse detected, all user tokens revoked",
			"user_id", stored.UserId, "token_id", stored.Id)
		return nil, ErrInvalidRefreshToken
	}

	if time.Now().After(stored.ExpiresAt) {
		return nil, ErrInvalidRefreshToken
	}

	// Rotate: revoke the presented token and issue a fresh pair.
	if err := s.repo.RevokeRefreshToken(stored.Id); err != nil {
		return nil, err
	}

	return s.issueTokenPair(stored.UserId)
}

func (s *Service) Logout(req *RefreshRequest) error {
	stored, err := s.repo.FindRefreshTokenByHash(utilities.HashToken(req.RefreshToken))
	if err != nil {
		// Idempotent: an unknown token is already "logged out".
		return nil
	}
	return s.repo.RevokeRefreshToken(stored.Id)
}

// issueTokenPair creates a new access token + refresh token and
// persists the refresh token's hash.
func (s *Service) issueTokenPair(userID uuid.UUID) (*TokenResponse, error) {
	accessToken, err := utilities.GenerateAccessToken(userID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utilities.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	if err := s.repo.CreateRefreshToken(&RefreshToken{
		Id:        uuid.New(),
		UserId:    userID,
		TokenHash: utilities.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(utilities.RefreshTokenTTL()),
	}); err != nil {
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(utilities.AccessTokenTTL().Seconds()),
	}, nil
}
