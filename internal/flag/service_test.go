package flag

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func initService() *Service {
	repo := NewMemoryRepository()
	service := NewService(repo)
	return service
}

func TestService_CreateAndGet(t *testing.T) {
	service := initService()

	expected := Flag{
		Key:     "new-checkout",
		Enabled: true,
	}

	err := service.CreateFlag(context.Background(), expected)
	require.NoError(t, err)

	actual, err := service.GetFlag(context.Background(), "new-checkout")
	require.NoError(t, err)

	assert.Equal(t, expected, actual)
}

func TestService_Create_InvalidFlag1(t *testing.T) {
	service := initService()

	expected := Flag{
		Key:     "  ",
		Enabled: true,
	}

	err := service.CreateFlag(context.Background(), expected)
	assert.ErrorIs(t, err, ErrInvalidFlagKey)
}

func TestService_Create_InvalidFlag2(t *testing.T) {
	service := initService()

	expected := Flag{
		Key:     " new-checkout ",
		Enabled: true,
	}

	err := service.CreateFlag(context.Background(), expected)
	assert.ErrorIs(t, err, ErrInvalidFlagKey)
}

func TestService_Create_DuplicateFlag(t *testing.T) {
	service := initService()

	flag := Flag{
		Key:     "new-checkout",
		Enabled: true,
	}

	err := service.CreateFlag(context.Background(), flag)
	require.NoError(t, err)

	err = service.CreateFlag(context.Background(), flag)
	assert.ErrorIs(t, err, ErrDuplicateFlag)
}

func TestService_Get_NotFound(t *testing.T) {
	service := initService()

	_, err := service.GetFlag(context.Background(), "new-checkout")

	assert.ErrorIs(t, err, ErrFlagNotFound)
}

func TestService_List_Empty(t *testing.T) {
	service := initService()

	flags, err := service.ListFlags(context.Background())
	require.NoError(t, err)

	assert.Empty(t, flags)
}

func TestService_List_Multiple(t *testing.T) {
	service := initService()

	flag1 := Flag{
		Key:     "new-checkout",
		Enabled: true,
	}
	err := service.CreateFlag(context.Background(), flag1)
	require.NoError(t, err)

	flag2 := Flag{
		Key:     "new-checkout1",
		Enabled: true,
	}
	err = service.CreateFlag(context.Background(), flag2)
	require.NoError(t, err)

	flags, err := service.ListFlags(context.Background())
	require.NoError(t, err)

	assert.Contains(t, flags, flag1)
	assert.Contains(t, flags, flag2)
}
