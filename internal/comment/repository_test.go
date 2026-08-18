package comment_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bymaul/go-crud/internal/comment"
	"github.com/bymaul/go-crud/internal/post"
	"github.com/bymaul/go-crud/internal/testutil"
	"github.com/bymaul/go-crud/internal/user"
)

func seedPostAndUser(t *testing.T, pool *pgxpool.Pool) (string, string) {
	t.Helper()
	userRepo := user.NewRepository(pool)
	u := &user.User{Name: "Test User", Email: "test@test.com", Password: "hashed"}
	require.NoError(t, userRepo.Create(context.Background(), u))

	postRepo := post.NewRepository(pool)
	p := &post.Post{UserID: u.ID, Title: "Test Post", Content: "Content"}
	require.NoError(t, postRepo.Create(context.Background(), p))

	return p.ID, u.ID
}

func TestRepository_Create(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := comment.NewRepository(pool)
	postID, userID := seedPostAndUser(t, pool)

	c := &comment.Comment{PostID: postID, UserID: userID, Body: "Nice post!"}
	err := repo.Create(context.Background(), c)

	require.NoError(t, err)
	assert.NotEmpty(t, c.ID)
	assert.False(t, c.CreatedAt.IsZero())
}

func TestRepository_GetByID(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := comment.NewRepository(pool)
	postID, userID := seedPostAndUser(t, pool)

	created := &comment.Comment{PostID: postID, UserID: userID, Body: "Hello"}
	require.NoError(t, repo.Create(context.Background(), created))

	found, err := repo.GetByID(context.Background(), created.ID)

	require.NoError(t, err)
	assert.Equal(t, created.ID, found.ID)
	assert.Equal(t, "Hello", found.Body)
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := comment.NewRepository(pool)

	_, err := repo.GetByID(context.Background(), "00000000-0000-0000-0000-000000000000")

	assert.ErrorIs(t, err, comment.ErrNotFound)
}

func TestRepository_ListByPostID(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := comment.NewRepository(pool)
	postID, userID := seedPostAndUser(t, pool)

	require.NoError(t, repo.Create(context.Background(), &comment.Comment{PostID: postID, UserID: userID, Body: "C1"}))
	require.NoError(t, repo.Create(context.Background(), &comment.Comment{PostID: postID, UserID: userID, Body: "C2"}))

	comments, total, err := repo.ListByPostID(context.Background(), postID, 0, 20)

	require.NoError(t, err)
	assert.Len(t, comments, 2)
	assert.Equal(t, 2, total)
}

func TestRepository_Update(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := comment.NewRepository(pool)
	postID, userID := seedPostAndUser(t, pool)

	c := &comment.Comment{PostID: postID, UserID: userID, Body: "Old"}
	require.NoError(t, repo.Create(context.Background(), c))

	c.Body = "New"
	err := repo.Update(context.Background(), c)

	require.NoError(t, err)

	found, err := repo.GetByID(context.Background(), c.ID)
	require.NoError(t, err)
	assert.Equal(t, "New", found.Body)
}

func TestRepository_Delete(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	repo := comment.NewRepository(pool)
	postID, userID := seedPostAndUser(t, pool)

	c := &comment.Comment{PostID: postID, UserID: userID, Body: "Bye"}
	require.NoError(t, repo.Create(context.Background(), c))

	err := repo.Delete(context.Background(), c.ID)

	require.NoError(t, err)
	_, err = repo.GetByID(context.Background(), c.ID)
	assert.ErrorIs(t, err, comment.ErrNotFound)
}
