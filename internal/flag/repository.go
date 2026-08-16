package flag

import (
	"context"
	"errors"
	"sync"
)

var ErrFlagNotFound = errors.New("flag not found")
var ErrDuplicateFlag = errors.New("duplicate flag")

type Repository interface {
	Create(ctx context.Context, flag Flag) error
	Get(ctx context.Context, key string) (Flag, error)
	List(ctx context.Context) ([]Flag, error)
}

type MemoryRepository struct {
	flags map[string]Flag
	mux   sync.RWMutex
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		flags: make(map[string]Flag),
	}
}

func (rep *MemoryRepository) Create(ctx context.Context, flag Flag) error {
	rep.mux.Lock()
	defer rep.mux.Unlock()
	_, err := rep.findBy(flag.Key)
	if err == nil {
		return ErrDuplicateFlag
	}
	if errors.Is(err, ErrFlagNotFound) {
		rep.flags[flag.Key] = flag
	}
	return nil
}

func (rep *MemoryRepository) Get(ctx context.Context, key string) (Flag, error) {
	rep.mux.RLock()
	defer rep.mux.RUnlock()
	return rep.findBy(key)
}

func (rep *MemoryRepository) findBy(key string) (Flag, error) {
	if flag, ok := rep.flags[key]; ok {
		return flag, nil
	}
	return Flag{}, ErrFlagNotFound
}

func (rep *MemoryRepository) List(ctx context.Context) ([]Flag, error) {
	rep.mux.RLock()
	defer rep.mux.RUnlock()
	flags := make([]Flag, 0, len(rep.flags))
	for _, value := range rep.flags {
		flags = append(flags, value)
	}
	return flags, nil
}
