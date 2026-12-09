package slip

import (
	"context"
	"fmt"
	"io"
)

type Service struct {
	provider Provider
}

func NewService(provider Provider) *Service {
	return &Service{
		provider: provider,
	}
}

func (s *Service) ParseSlip(
	ctx context.Context,
	filename string,
	contentType string,
	file io.Reader,
) (*ParseSlipResponse, error) {
	result, err := s.provider.ParseSlip(
		ctx,
		filename,
		contentType,
		file,
	)
	if err != nil {
		return nil, fmt.Errorf("parse slip: %w", err)
	}

	return result, nil
}
