package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/salhe123/EventBooking/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the GORM connection and the non-transaction store.
type DB struct {
	orm *gorm.DB
	*repo
}

type repo struct {
	db *gorm.DB
}

func Connect(ctx context.Context, databaseURL string) (*DB, error) {
	var last error
	for attempt := 1; attempt <= 30; attempt++ {
		orm, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
			SkipDefaultTransaction: true,
			Logger:                 logger.Default.LogMode(logger.Silent),
		})
		if err == nil {
			sqlDB, derr := orm.DB()
			if derr != nil {
				err = derr
			} else {
				pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
				err = sqlDB.PingContext(pingCtx)
				cancel()
				if err == nil {
					return &DB{orm: orm, repo: &repo{db: orm}}, nil
				}
				_ = sqlDB.Close()
			}
		}
		last = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, fmt.Errorf("connect postgres: %w", last)
}

func (db *DB) Close() {
	sqlDB, err := db.orm.DB()
	if err == nil {
		_ = sqlDB.Close()
	}
}

func (db *DB) WithinTx(ctx context.Context, fn func(ctx context.Context, store domain.Store) error) error {
	return db.orm.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(ctx, &repo{db: tx})
	})
}

func (r *repo) orm(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx)
}

func mapErr(err error, notFound string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.E(domain.ErrNotFound, notFound)
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.E(domain.ErrConflict, "that record already exists")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.E(domain.ErrConflict, "that record already exists")
	}
	return err
}

func missing(res *gorm.DB, msg string) error {
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.E(domain.ErrNotFound, msg)
	}
	return nil
}
