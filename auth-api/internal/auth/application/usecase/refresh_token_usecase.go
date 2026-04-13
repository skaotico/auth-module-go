package usecase

import (
	"context"

	"github.com/skaotico/auth-api/internal/auth/application/dto"
	"github.com/skaotico/auth-api/internal/auth/domain/exception"
	"github.com/skaotico/auth-api/internal/auth/domain/service"
)

type RefreshTokenUseCase struct {
	tokenService service.TokenService
}

func NewRefreshTokenUseCase(tokenService service.TokenService) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		tokenService: tokenService,
	}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, req dto.RefreshTokenRequest) (dto.LoginResponse, error) {
	userID, err := uc.tokenService.ValidateToken(ctx, req.RefreshToken)
	if err != nil {
		return dto.LoginResponse{}, exception.ErrTokenInvalid
	}

	newToken, err := uc.tokenService.GenerateToken(ctx, userID)
	if err != nil {
		return dto.LoginResponse{}, exception.ErrInternalServer
	}

	newRefreshToken, err := uc.tokenService.GenerateRefreshToken(ctx, userID)
	if err != nil {
		return dto.LoginResponse{}, exception.ErrInternalServer
	}

	return dto.LoginResponse{
		Token:        newToken,
		RefreshToken: newRefreshToken,
	}, nil
}
