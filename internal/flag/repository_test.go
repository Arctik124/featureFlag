package flag

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryRepository_CreateAndGet(t *testing.T) {
	repo := NewMemoryRepository()

	expected := Flag{
		Key:     "new-checkout",
		Enabled: true,
	}

	err := repo.Create(context.Background(), expected)
	require.NoError(t, err)

	actual, err := repo.Get(context.Background(), "new-checkout")
	require.NoError(t, err)

	assert.Equal(t, expected, actual)
}

func TestMemoryRepository_Create_DuplicateFlag(t *testing.T) {
	repo := NewMemoryRepository()

	flag := Flag{
		Key:     "new-checkout",
		Enabled: true,
	}

	err := repo.Create(context.Background(), flag)
	require.NoError(t, err)

	err = repo.Create(context.Background(), flag)
	assert.ErrorIs(t, err, ErrDuplicateFlag)

	flags, err := repo.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, flags, 1)
}

func TestMemoryRepository_Get_NotFound(t *testing.T) {
	repo := NewMemoryRepository()

	_, err := repo.Get(context.Background(), "new-checkout")

	assert.ErrorIs(t, err, ErrFlagNotFound)
}

func TestMemoryRepository_List_Empty(t *testing.T) {
	repo := NewMemoryRepository()

	flags, err := repo.List(context.Background())
	require.NoError(t, err)

	assert.Empty(t, flags)
}

func TestMemoryRepository_List_Multiple(t *testing.T) {
	repo := NewMemoryRepository()

	flag1 := Flag{
		Key:     "new-checkout",
		Enabled: true,
	}
	err := repo.Create(context.Background(), flag1)
	require.NoError(t, err)

	flag2 := Flag{
		Key:     "new-checkout1",
		Enabled: true,
	}
	err = repo.Create(context.Background(), flag2)
	require.NoError(t, err)

	flags, err := repo.List(context.Background())
	require.NoError(t, err)

	assert.Contains(t, flags, flag1)
	assert.Contains(t, flags, flag2)
}

func TestMemoryRepository_List_ReturnsCopy(t *testing.T) {
	repo := NewMemoryRepository()

	flag1 := Flag{
		Key:     "new-checkout",
		Enabled: true,
	}
	err := repo.Create(context.Background(), flag1)
	require.NoError(t, err)

	flags, err := repo.List(context.Background())
	require.NoError(t, err)

	assert.Contains(t, flags, flag1)

	flags[0].Enabled = false

	flags, err = repo.List(context.Background())
	require.NoError(t, err)

	assert.Contains(t, flags, flag1)
}

func TestMemoryRepository_ConcurrencyRW(t *testing.T) {
	repo := NewMemoryRepository()

	var wg sync.WaitGroup

	for i := range 100 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := repo.Create(context.Background(), Flag{
				Key:     fmt.Sprintf("flag-%d", i),
				Enabled: true,
			})
			require.NoError(t, err)

			_, err = repo.List(context.Background())
			require.NoError(t, err)
		}(i)
	}

	wg.Wait()

	flags, err := repo.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, flags, 100)
}
