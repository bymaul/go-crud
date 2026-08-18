package post_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bymaul/go-crud/internal/post"
	"github.com/bymaul/go-crud/internal/testutil"
	"github.com/bymaul/go-crud/internal/user"
)

func seedUser(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	u := &user.User{Name: "Test User", Email: "test@test.com", Password: "hashed"}
	err := user.NewRepository(pool).Create(context.Background(), u)
	require.NoError(t, err)
	return u.ID
}

func TestRepository_Create(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := post.NewRepository(pool)
	userID := seedUser(t, pool)

	p := &post.Post{UserID: userID, Title: "Hello", Content: "World"}
	err := repo.Create(context.Background(), p)

	require.NoError(t, err)
	assert.NotEmpty(t, p.ID)
	assert.False(t, p.CreatedAt.IsZero())
}

func TestRepository_GetByID(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := post.NewRepository(pool)
	userID := seedUser(t, pool)

	created := &post.Post{UserID: userID, Title: "Hello", Content: "World"}
	require.NoError(t, repo.Create(context.Background(), created))

	found, err := repo.GetByID(context.Background(), created.ID)

	require.NoError(t, err)
	assert.Equal(t, created.ID, found.ID)
	assert.Equal(t, "Hello", found.Title)
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := post.NewRepository(pool)

	_, err := repo.GetByID(context.Background(), "00000000-0000-0000-0000-000000000000")

	assert.ErrorIs(t, err, post.ErrNotFound)
}

func TestRepository_List(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := post.NewRepository(pool)
	userID := seedUser(t, pool)

	require.NoError(t, repo.Create(context.Background(), &post.Post{UserID: userID, Title: "P1", Content: "C1"}))
	require.NoError(t, repo.Create(context.Background(), &post.Post{UserID: userID, Title: "P2", Content: "C2"}))

	posts, total, err := repo.List(context.Background(), 0, 20)

	require.NoError(t, err)
	assert.Len(t, posts, 2)
	assert.Equal(t, 2, total)
}

func TestRepository_ListByUserID(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := post.NewRepository(pool)
	userID := seedUser(t, pool)

	require.NoError(t, repo.Create(context.Background(), &post.Post{UserID: userID, Title: "P1", Content: "C1"}))

	posts, total, err := repo.ListByUserID(context.Background(), userID, 0, 20)

	require.NoError(t, err)
	assert.Len(t, posts, 1)
	assert.Equal(t, 1, total)
}

func TestRepository_Update(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := post.NewRepository(pool)
	userID := seedUser(t, pool)

	p := &post.Post{UserID: userID, Title: "Old", Content: "Old"}
	require.NoError(t, repo.Create(context.Background(), p))

	p.Title = "New"
	p.Content = "New content"
	err := repo.Update(context.Background(), p)

	require.NoError(t, err)

	found, err := repo.GetByID(context.Background(), p.ID)
	require.NoError(t, err)
	assert.Equal(t, "New", found.Title)
	assert.Equal(t, "New content", found.Content)
}

func TestRepository_Delete(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := post.NewRepository(pool)
	userID := seedUser(t, pool)

	p := &post.Post{UserID: userID, Title: "Hello", Content: "World"}
	require.NoError(t, repo.Create(context.Background(), p))

	err := repo.Delete(context.Background(), p.ID)

	require.NoError(t, err)
	_, err = repo.GetByID(context.Background(), p.ID)
	assert.ErrorIs(t, err, post.ErrNotFound)
}
