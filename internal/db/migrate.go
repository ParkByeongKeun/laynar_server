package db

import (
	"context"
	"database/sql"
	"fmt"
)

const createSessionsTable = `
CREATE TABLE IF NOT EXISTS sessions (
  id CHAR(32) PRIMARY KEY,
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`

const createSnapshotsTable = `
CREATE TABLE IF NOT EXISTS snapshots (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  session_id CHAR(32) NOT NULL,
  ts DATETIME(6) NOT NULL,
  sample_count INT NOT NULL,
  f1_real INT NOT NULL, f1_imag INT NOT NULL, f1_amp DOUBLE NOT NULL,
  f2_real INT NOT NULL, f2_imag INT NOT NULL, f2_amp DOUBLE NOT NULL,
  f3_real INT NOT NULL, f3_imag INT NOT NULL, f3_amp DOUBLE NOT NULL,
  f4_real INT NOT NULL, f4_imag INT NOT NULL, f4_amp DOUBLE NOT NULL,
  f5_real INT NOT NULL, f5_imag INT NOT NULL, f5_amp DOUBLE NOT NULL,
  f6_real INT NOT NULL, f6_imag INT NOT NULL, f6_amp DOUBLE NOT NULL,
  f7_real INT NOT NULL, f7_imag INT NOT NULL, f7_amp DOUBLE NOT NULL,
  f8_real INT NOT NULL, f8_imag INT NOT NULL, f8_amp DOUBLE NOT NULL,
  FOREIGN KEY (session_id) REFERENCES sessions(id),
  INDEX idx_snapshots_ts (ts),
  INDEX idx_snapshots_session (session_id, ts)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`

func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, createSessionsTable); err != nil {
		return fmt.Errorf("create sessions table: %w", err)
	}
	if _, err := db.ExecContext(ctx, createSnapshotsTable); err != nil {
		return fmt.Errorf("create snapshots table: %w", err)
	}
	return nil
}

func ListTables(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SHOW TABLES")
	if err != nil {
		return nil, fmt.Errorf("show tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan table name: %w", err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tables, nil
}
