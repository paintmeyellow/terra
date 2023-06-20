package usecases

import (
	"context"
	"fmt"
)

type CreateServiceUcase struct {
	gitInitUcase    *GitInitUcase
	genMetricsUcase *GenMetricsUcase
}

func NewCreateServiceUcase(
	gitInitUcase *GitInitUcase,
	genMetricsUcase *GenMetricsUcase,
) *CreateServiceUcase {
	return &CreateServiceUcase{
		gitInitUcase:    gitInitUcase,
		genMetricsUcase: genMetricsUcase,
	}
}

func (ucase *CreateServiceUcase) Handle(ctx context.Context, path string) error {
	err := ucase.gitInitUcase.Handle(ctx, path)
	if err != nil {
		return fmt.Errorf("GitInitUcase error: %w", err)
	}
	err = ucase.genMetricsUcase.Handle(ctx, path)
	if err != nil {
		return fmt.Errorf("GenMetricsUcase error: %w", err)
	}
	return nil
}
