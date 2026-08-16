package flag

import (
	"context"
	"errors"
)

var ErrFlagNotFound = errors.New("flag not found")
var ErrDuplicateFlag = errors.New("duplicate flag")

type Repository interface {
	Create(ctx context.Context, flag Flag) error
	Get(ctx context.Context, key string) (Flag, error)
	List(ctx context.Context) ([]Flag, error)
}
