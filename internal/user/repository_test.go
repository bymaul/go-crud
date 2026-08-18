package user_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bymaul/go-crud/internal/testutil"
	"github.com/bymaul/go-crud/internal/user"
)

func TestRepository_Create(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	u := &user.User{Name: "Alice", Email: "alice@example.com", Password: "hashed"}
	err := repo.Create(context.Background(), u)

	require.NoError(t, err)
	assert.NotEmpty(t, u.ID)
	assert.False(t, u.CreatedAt.IsZero())
	assert.False(t, u.UpdatedAt.IsZero())
	assert.Equal(t, "Alice", u.Name)
	assert.Equal(t, "alice@example.com", u.Email)
}

func TestRepository_GetByID(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	created := &user.User{Name: "Bob", Email: "bob@example.com", Password: "hashed"}
	require.NoError(t, repo.Create(context.Background(), created))

	found, err := repo.GetByID(context.Background(), created.ID)

	require.NoError(t, err)
	assert.Equal(t, created.ID, found.ID)
	assert.Equal(t, "Bob", found.Name)
	assert.Equal(t, "bob@example.com", found.Email)
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	_, err := repo.GetByID(context.Background(), "00000000-0000-0000-0000-000000000000")

	assert.ErrorIs(t, err, user.ErrNotFound)
}

func TestRepository_GetByEmail(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	created := &user.User{Name: "Carol", Email: "carol@example.com", Password: "hashed"}
	require.NoError(t, repo.Create(context.Background(), created))

	found, err := repo.GetByEmail(context.Background(), "carol@example.com")

	require.NoError(t, err)
	assert.Equal(t, created.ID, found.ID)
}

func TestRepository_List(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	require.NoError(t, repo.Create(context.Background(), &user.User{Name: "User1", Email: "u1@test.com", Password: "h"}))
	require.NoError(t, repo.Create(context.Background(), &user.User{Name: "User2", Email: "u2@test.com", Password: "h"}))

	users, total, err := repo.List(context.Background(), 0, 20)

	require.NoError(t, err)
	assert.Len(t, users, 2)
	assert.Equal(t, 2, total)
}

func TestRepository_Update(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	u := &user.User{Name: "Dave", Email: "dave@example.com", Password: "hashed"}
	require.NoError(t, repo.Create(context.Background(), u))

	u.Name = "David"
	u.Email = "david@example.com"
	err := repo.Update(context.Background(), u)

	require.NoError(t, err)

	found, err := repo.GetByID(context.Background(), u.ID)
	require.NoError(t, err)
	assert.Equal(t, "David", found.Name)
	assert.Equal(t, "david@example.com", found.Email)
}

func TestRepository_Update_NotFound(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	u := &user.User{ID: "00000000-0000-0000-0000-000000000000", Name: "Ghost", Email: "ghost@test.com"}
	err := repo.Update(context.Background(), u)

	assert.ErrorIs(t, err, user.ErrNotFound)
}

func TestRepository_Delete(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	u := &user.User{Name: "Eve", Email: "eve@example.com", Password: "hashed"}
	require.NoError(t, repo.Create(context.Background(), u))

	err := repo.Delete(context.Background(), u.ID)

	require.NoError(t, err)

	_, err = repo.GetByID(context.Background(), u.ID)
	assert.ErrorIs(t, err, user.ErrNotFound)
}

func TestRepository_Delete_NotFound(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := user.NewRepository(pool)

	err := repo.Delete(context.Background(), "00000000-0000-0000-0000-000000000000")

	assert.ErrorIs(t, err, user.ErrNotFound)
}
