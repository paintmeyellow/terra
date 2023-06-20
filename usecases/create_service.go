package usecases

import (
	"context"
	"fmt"
)

type CreateServiceUcase struct {
	gitInitUcase *GitInitUcase
}

func NewCreateServiceUcase(gitInitUcase *GitInitUcase) *CreateServiceUcase {
	return &CreateServiceUcase{
		gitInitUcase: gitInitUcase,
	}
}

func (ucase *CreateServiceUcase) Handle(ctx context.Context, path string) error {
	err := ucase.gitInitUcase.Handle(ctx, path)
	if err != nil {
		return fmt.Errorf("GitInitUcase error: %w", err)
	}
	return nil
}
