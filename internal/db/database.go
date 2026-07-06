package db

import (
	"context"
	"database/sql"
	"fmt"
)

func EnsureDatabase(ctx context.Context, cfg Config) error {
	conn, err := sql.Open("mysql", cfg.ServerDSN())
	if err != nil {
		return fmt.Errorf("open mysql server: %w", err)
	}
	defer conn.Close()

	query := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		cfg.Database,
	)
	if _, err := conn.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create database %q: %w", cfg.Database, err)
	}

	return nil
}
