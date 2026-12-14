package usecase

import (
	"context"

	"hr-backend/internal/domain"
)

// SyncVacancies fetches vacancies from Sobes and persists them. If Sobes is
// unavailable the stored vacancies are left untouched. A successful but empty
// response is treated as suspicious and does not archive anything.
func (uc *UseCase) SyncVacancies(ctx context.Context) (domain.SyncResult, error) {
	vacancies, err := uc.sobesClient.FetchVacancies(ctx)
	if err != nil {
		return domain.SyncResult{}, err
	}
	if len(vacancies) == 0 {
		return domain.SyncResult{Fetched: 0}, nil
	}
	return uc.vacancyRepo.SaveSync(ctx, vacancies)
}

func (uc *UseCase) ListVacancies(ctx context.Context, limit, offset int) ([]domain.Vacancy, int, error) {
	return uc.vacancyRepo.List(ctx, limit, offset)
}
