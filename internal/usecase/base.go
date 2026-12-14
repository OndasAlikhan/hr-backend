package usecase

import (
	"context"
	"errors"

	"hr-backend/internal/domain"
)

type UseCase struct {
	userRepo    UserRepository
	articleRepo ArticleRepository
	vacancyRepo VacancyRepository
	sobesClient SobesClient
}

func New(userRepo UserRepository, articleRepo ArticleRepository, vacancyRepo VacancyRepository, sobesClient SobesClient) *UseCase {
	return &UseCase{
		userRepo:    userRepo,
		articleRepo: articleRepo,
		vacancyRepo: vacancyRepo,
		sobesClient: sobesClient,
	}
}

// getProfile returns the profile linked to the principal. found is false when
// the profile does not exist yet (no creation performed).
func (uc *UseCase) getProfile(ctx context.Context, p domain.Principal) (domain.User, bool, error) {
	u, err := uc.userRepo.GetByKeycloakID(ctx, p.KeycloakUserID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, false, nil
	}
	if err != nil {
		return domain.User{}, false, err
	}
	return u, true, nil
}

// ensureProfile returns the principal's profile, creating an empty one when it
// does not exist yet.
func (uc *UseCase) ensureProfile(ctx context.Context, p domain.Principal) (domain.User, error) {
	u, found, err := uc.getProfile(ctx, p)
	if err != nil {
		return domain.User{}, err
	}
	if found {
		return u, nil
	}

	created, err := uc.userRepo.Create(ctx, domain.User{KeycloakUserID: p.KeycloakUserID})
	if err != nil {
		if again, err2 := uc.userRepo.GetByKeycloakID(ctx, p.KeycloakUserID); err2 == nil {
			return again, nil
		}
		return domain.User{}, err
	}
	return created, nil
}

func applyProfilePatch(u *domain.User, patch ProfilePatch) {
	if patch.FullName.Set {
		u.FullName = patch.FullName.Value
	}
	if patch.Position.Set {
		u.Position = patch.Position.Value
	}
	if patch.AvatarURL.Set {
		u.AvatarURL = patch.AvatarURL.Value
	}
	if patch.Bio.Set {
		u.Bio = patch.Bio.Value
	}
}

func equalStrPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
