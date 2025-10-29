package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"

	"github.com/zhenghowy/arbitrage-backend/internal/config"
)

func normalizeDriver(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "postgres", "pg", "postgresql":
		return "postgres"
	case "mysql":
		return "mysql"
	default:
		return name
	}
}

func buildDSN(dbc config.DBConfig) (string, error) {
	drv := normalizeDriver(dbc.Driver)
	if strings.TrimSpace(drv) == "" {
		return "", fmt.Errorf("db driver is empty")
	}
	switch drv {
	case "postgres":
		// postgres://user:pass@host:port/dbname?sslmode=disable
		user := strings.TrimSpace(dbc.User)
		pass := strings.TrimSpace(dbc.Password)
		host := strings.TrimSpace(dbc.Host)
		port := strings.TrimSpace(dbc.Port)
		name := strings.TrimSpace(dbc.Name)
		ssl := strings.TrimSpace(dbc.SSLMode)
		if ssl == "" {
			ssl = "disable"
		}
		return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, name, ssl), nil
	case "mysql":
		// user:pass@tcp(host:port)/dbname?parseTime=true&loc=Local
		user := strings.TrimSpace(dbc.User)
		pass := strings.TrimSpace(dbc.Password)
		host := strings.TrimSpace(dbc.Host)
		port := strings.TrimSpace(dbc.Port)
		name := strings.TrimSpace(dbc.Name)
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local", user, pass, host, port, name), nil
	default:
		return "", fmt.Errorf("unsupported driver: %s", drv)
	}
}

// Open opens a sql.DB based on config and pings it.
func Open(dbc config.DBConfig) (*sql.DB, error) {
	if !dbc.Enabled {
		return nil, fmt.Errorf("db is disabled")
	}
	drv := normalizeDriver(dbc.Driver)
	dsn, err := buildDSN(dbc)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("db dsn is empty")
	}
	db, err := sql.Open(drv, dsn)
	if err != nil {
		return nil, err
	}
	if dbc.MaxOpenConns > 0 {
		db.SetMaxOpenConns(dbc.MaxOpenConns)
	}
	if dbc.MaxIdleConns > 0 {
		db.SetMaxIdleConns(dbc.MaxIdleConns)
	}
	if dbc.ConnMaxLifetimeSec > 0 {
		db.SetConnMaxLifetime(time.Duration(dbc.ConnMaxLifetimeSec) * time.Second)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}