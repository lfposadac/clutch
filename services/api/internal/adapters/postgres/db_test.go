package postgres

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Con TEST_DATABASE_URL apunta a un PostgreSQL de pruebas; sin ella se omite.
func testPool(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	return url
}

func TestMigrateIsIdempotentAndConcurrent(t *testing.T) {
	ctx := context.Background()
	pool, err := Open(ctx, testPool(t))
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	// Varias instancias a la vez: el advisory lock serializa.
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Go(func() { errs[i] = Migrate(ctx, pool) })
	}
	wg.Wait()
	for _, e := range errs {
		require.NoError(t, e)
	}
	var n int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations WHERE version='0001_base'`).Scan(&n))
	assert.Equal(t, 1, n)
}

func TestOpenRejectsBadURL(t *testing.T) {
	_, err := Open(context.Background(), "::no es una url::")
	assert.Error(t, err)
}
