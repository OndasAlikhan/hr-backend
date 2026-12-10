package usecase

import (
	"context"
	"testing"

	"hr-backend/internal/domain"
)

func TestCreateUser(t *testing.T) {
	repo := &UserRepositoryMock{
		CreateFunc: func(ctx context.Context, u domain.User) (int64, error) {
			return 1, nil
		},
	}
	uc := New(repo, &ArticleRepositoryMock{})

	id, err := uc.CreateUser(context.Background(), domain.User{Name: "a", Email: "a@b.c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 1 {
		t.Fatalf("expected id 1, got %d", id)
	}
	if len(repo.CreateCalls()) != 1 {
		t.Fatalf("expected 1 create call, got %d", len(repo.CreateCalls()))
	}
}
