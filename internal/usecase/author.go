package usecase

import (
	"context"

	"hr-backend/internal/domain"
)

func (uc *UseCase) GetMyProfile(ctx context.Context, p domain.Principal) (domain.User, error) {
	return uc.ensureProfile(ctx, p)
}

func (uc *UseCase) UpdateMyProfile(ctx context.Context, p domain.Principal, patch ProfilePatch) (domain.User, error) {
	u, err := uc.userRepo.GetByKeycloakID(ctx, p.KeycloakUserID)
	if err != nil {
		return domain.User{}, err
	}
	applyProfilePatch(&u, patch)
	return uc.userRepo.Update(ctx, u)
}

func (uc *UseCase) GetAuthorByID(ctx context.Context, id string) (domain.User, error) {
	return uc.userRepo.GetByID(ctx, id)
}

func (uc *UseCase) ListAuthors(ctx context.Context, limit, offset int) ([]domain.User, int, error) {
	total, err := uc.userRepo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	users, err := uc.userRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (uc *UseCase) UpdateAuthorByID(ctx context.Context, id string, patch ProfilePatch) (domain.User, error) {
	u, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	applyProfilePatch(&u, patch)
	return uc.userRepo.Update(ctx, u)
}
