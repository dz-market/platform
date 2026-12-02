package postgres

import (
	"cmp"
	"io/fs"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

const defaultImage = "postgres:18-alpine"

type Options struct {
	Image         string
	MigrationsDir fs.FS
}

func Start(t *testing.T, opts Options) *pgxpool.Pool {
	t.Helper()

	ctr, err := tcpostgres.Run(
		t.Context(),
		cmp.Or(opts.Image, defaultImage),
		tcpostgres.WithDatabase("test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)

	if err != nil {
		t.Fatalf("start postgreSQL container: %v", err)
	}

	dsn, err := ctr.ConnectionString(t.Context(), "sslmode=disable")
	if err != nil {
		t.Fatalf("get postgresSQL connection string: %v", err)
	}

	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("open postgreSQL pool: %v", err)
	}

	t.Cleanup(pool.Close)

	db := stdlib.OpenDBFromPool(pool)

	t.Cleanup(
		func() {
			if err := db.Close(); err != nil {
				t.Fatalf("close postgreSQL client used for migrations: %v", err)
			}
		},
	)

	migrations, err := goose.NewProvider(goose.DialectPostgres, db, opts.MigrationsDir)
	if err != nil {
		t.Fatalf("create goose provider: %v", err)
	}

	_, err = migrations.Up(t.Context())
	if err != nil {
		t.Fatalf("apply postgreSQL migrations: %v", err)
	}

	return pool
}
