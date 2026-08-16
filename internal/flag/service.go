package flag

import (
	"context"
	"errors"
	"strings"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

var ErrInvalidFlagKey = errors.New("invalid key")

func (s *Service) CreateFlag(ctx context.Context, flag Flag) error {
	err := s.validateKey(ctx, flag)
	if err != nil {
		return err
	}

	err = s.repo.Create(ctx, flag)
	return err
}

func (s *Service) validateKey(ctx context.Context, flag Flag) error {
	if len(strings.TrimSpace(flag.Key)) == 0 {
		return ErrInvalidFlagKey
	}
	if flag.Key != strings.TrimSpace(flag.Key) {
		return ErrInvalidFlagKey
	}
	return nil
}

func (s *Service) GetFlag(ctx context.Context, key string) (Flag, error) {
	return s.repo.Get(ctx, key)
}

func (s *Service) ListFlags(ctx context.Context) ([]Flag, error) {
	return s.repo.List(ctx)
}
