// ============================================================
// @file: login_usecase.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Caso de uso para la autenticación de usuarios.
// ============================================================
package usecase

import (
	"context"

	"github.com/skaotico/auth-api/internal/auth/application/dto"
	"github.com/skaotico/auth-api/internal/auth/domain/exception"
	"github.com/skaotico/auth-api/internal/auth/domain/repository"
	"github.com/skaotico/auth-api/internal/auth/domain/service"
)

type LoginUseCase struct {
	userRepo     repository.UserRepository
	tokenRepo    repository.TokenRepository
	tokenService service.TokenService
}

func NewLoginUseCase(userRepo repository.UserRepository, tokenRepo repository.TokenRepository, tokenService service.TokenService) *LoginUseCase {
	return &LoginUseCase{
		userRepo:     userRepo,
		tokenRepo:    tokenRepo,
		tokenService: tokenService,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	user, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return dto.LoginResponse{}, exception.ErrUserNotFound
	}

	if user == nil || !user.CheckPassword(req.Password) {
		return dto.LoginResponse{}, exception.ErrInvalidCredentials
	}

	token, err := uc.tokenService.GenerateToken(ctx, user.ID())
	if err != nil {
		return dto.LoginResponse{}, exception.ErrInternalServer
	}

	refreshToken, err := uc.tokenService.GenerateRefreshToken(ctx, user.ID())
	if err != nil {
		return dto.LoginResponse{}, exception.ErrInternalServer
	}

	err = uc.tokenRepo.SaveSession(
		ctx,
		user.ID(),
		token,
		refreshToken,
		uc.tokenService.GetAccessExpiration(),
		uc.tokenService.GetRefreshExpiration(),
	)
	if err != nil {
		return dto.LoginResponse{}, exception.ErrInternalServer
	}

	return dto.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}
