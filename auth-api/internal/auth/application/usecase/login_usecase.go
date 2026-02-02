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
	"errors"
	"time"

	"github.com/skaotico/auth-api/internal/auth/application/dto"
	"github.com/skaotico/auth-api/internal/auth/domain/repository"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/security/jwt"
)

type LoginUseCase struct {
	userRepo   repository.UserRepository
	tokenRepo  repository.TokenRepository
	jwtService jwt.JWTService
}

func NewLoginUseCase(userRepo repository.UserRepository, tokenRepo repository.TokenRepository, jwtService jwt.JWTService) *LoginUseCase {
	return &LoginUseCase{
		userRepo:   userRepo,
		tokenRepo:  tokenRepo,
		jwtService: jwtService,
	}
}

func (loginUc *LoginUseCase) Execute(req dto.LoginRequest) (dto.LoginResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := loginUc.userRepo.FindByEmailAndPassword(ctx, req.Email, req.Password)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	if user == nil {
		return dto.LoginResponse{}, errors.New("credenciales inválidas")
	}

	token, err := loginUc.jwtService.GenerateToken(user.ID())
	if err != nil {
		return dto.LoginResponse{}, err
	}

	refreshToken, err := loginUc.jwtService.GenerateRefreshToken(user.ID())
	if err != nil {
		return dto.LoginResponse{}, err
	}

	// err = loginUc.tokenRepo.SaveSession(ctx, user.ID(), token, refreshToken, loginUc.jwtService.GetAccessExpiration(), loginUc.jwtService.GetRefreshExpiration())
	// if err != nil {
	// 	return dto.LoginResponse{}, err
	// }

	return dto.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}
