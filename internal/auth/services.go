package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/Abhishek48Shah/blog/internal/token"
	"github.com/Abhishek48Shah/blog/internal/util"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	storage  *Storage
	tokenSvc *token.TokenService
}

func NewAuthService(storage *Storage, tokenService *token.TokenService) *AuthService {
	return &AuthService{storage: storage, tokenSvc: tokenService}
}
func (s *AuthService) GetByEmail(ctx context.Context, data *LoginInput) (*token.IssuedToken, error) {
	var user User
	err := s.storage.FindByEmail(ctx, data.Email, &user)
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data.Password)); err != nil {
		return nil, util.UnauthorizedErr("invalid email or password", fmt.Errorf("comparing hash password: %w", err))
	}
	result, err := s.tokenSvc.GenerateNewToken()
	if err != nil {
		return nil, err
	}
	session := Session{Id: user.ID, Role: user.Role}
	marshaledSession, err := marshalSessios(&session)
	if err != nil {
		return nil, util.InternalServerErr("internal server error", fmt.Errorf("session marshal: %w", err))
	}
	expireAt := time.Until(result.ExpireAt)
	if err := s.storage.StoreSession(ctx, &result.Key, expireAt, marshaledSession); err != nil {
		return nil, err
	}
	return result, nil
}
func (s *AuthService) Register(ctx context.Context, data *SignupInput) (*token.IssuedToken, error) {
	isExist, err := s.storage.Check(ctx, data.Email)
	if err != nil {
		return nil, err
	}
	if isExist {
		return nil, util.ConflictErr("email already registered", fmt.Errorf("registration attempted with an existing email"))
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), 12)
	if err != nil {
		return nil, util.InternalServerErr("internal server error", err)
	}
	data.Password = string(hashedPassword)
	var user User
	err = s.storage.Create(ctx, data, &user)
	if err != nil {
		return nil, err
	}
	result, err := s.tokenSvc.GenerateNewToken()
	if err != nil {
		return nil, err
	}
	expireAt := time.Until(result.ExpireAt)
	session := Session{Id: user.ID, Role: user.Role}
	marshaledSession, err := marshalSessios(&session)
	if err != nil {
		return nil, util.InternalServerErr("internal server error", fmt.Errorf("session marshal: %w", err))
	}
	if err := s.storage.StoreSession(ctx, &result.Key, expireAt, marshaledSession); err != nil {
		return nil, err
	}
	return result, nil
}
func (s *AuthService) Logout(ctx context.Context, key string) error {
	if err := s.storage.DeleteSession(ctx, key); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
