package flag

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostgresRepository_CreateAndGet(t *testing.T) {
	repo := initRepo(t)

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

func initRepo(t *testing.T) *PostgresRepository {
	pool, err := pgxpool.New(context.Background(), "postgres://featureflags:featureflags@localhost:5432/featureflags?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "TRUNCATE table feature_flags")
		pool.Close()
	})
	err = pool.Ping(context.Background())
	require.NoError(t, err)
	fmt.Println("Connected to postgres")
	_, err = pool.Exec(t.Context(), "TRUNCATE table feature_flags")
	require.NoError(t, err)
	return NewPostgresRepository(pool)
}

func TestPostgresRepository_Create_DuplicateFlag(t *testing.T) {
	repo := initRepo(t)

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

func TestPostgresRepository_Get_NotFound(t *testing.T) {
	repo := initRepo(t)

	_, err := repo.Get(context.Background(), "new-checkout")

	assert.ErrorIs(t, err, ErrFlagNotFound)
}

func TestPostgresRepository_List_Empty(t *testing.T) {
	repo := initRepo(t)

	flags, err := repo.List(context.Background())
	require.NoError(t, err)

	assert.Empty(t, flags)
}

func TestPostgresRepository_List_Multiple(t *testing.T) {
	repo := initRepo(t)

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

func TestPostgresRepository_ConcurrencyRW(t *testing.T) {
	repo := initRepo(t)

	var wg sync.WaitGroup
	errorChan := make(chan error, 200)

	for i := range 100 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := repo.Create(context.Background(), Flag{
				Key:     fmt.Sprintf("flag-%d", i),
				Enabled: true,
			})
			errorChan <- err

			_, err = repo.List(context.Background())
			errorChan <- err
		}(i)
	}

	wg.Wait()
	close(errorChan)
	for err := range errorChan {
		require.NoError(t, err)
	}

	flags, err := repo.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, flags, 100)
}
