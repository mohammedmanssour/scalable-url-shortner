package zookeeper

import (
	"fmt"
	"strings"

	dbr "github.com/gocraft/dbr/v2"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

type dbShard struct {
	ID       int    `mapstructure:"id"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Database string `mapstructure:"database"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Schema   string `mapstructure:"schema"`
	Ref      int    `mapstructure:"ref"`

	Conn *dbr.Connection
}

func (self *dbShard) DSN() (string, error) {
	if self.IsLogicalShard() {
		return "", ErrLogicalShard
	}

	query := []string{
		"sslmode=disable",
		fmt.Sprintf("user=%s", self.Username),
		"connect_timeout=30",
	}
	if self.Password != "" {
		query = append(query, fmt.Sprintf("password=%s", self.Password))
	}

	queryString := strings.Join(query, " ")

	return fmt.Sprintf(
		"host=%s port=%d dbname=%s %s",
		self.Host, self.Port, self.Database, queryString,
	), nil
}

func (self *dbShard) Connect() error {
	dsn, err := self.DSN()
	if err != nil {
		return err
	}

	// Open connection
	conn, err := dbr.Open("postgres", dsn, nil)
	if err != nil {
		return fmt.Errorf("failed to open connection to shard %d: %w", self.ID, err)
	}

	// Configure connection pool
	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(10)

	// Test the connection
	if err := conn.Ping(); err != nil {
		conn.Close()
		return fmt.Errorf("failed to ping shard %d: %w", self.ID, err)
	}

	self.Conn = conn

	return nil
}

func (self *dbShard) Close() error {
	if self.IsLogicalShard() || self.Conn == nil {
		return nil
	}
	return self.Conn.Close()
}

func (self *dbShard) NewSession() (*dbr.Session, error) {
	session := self.Conn.NewSession(nil)

	// Set search_path for this session
	_, err := session.Exec(fmt.Sprintf("SET search_path TO %s", self.Schema))
	if err != nil {
		return nil, fmt.Errorf("failed to set schema %s: %w", self.Schema, err)
	}

	return session, nil
}

func (self *dbShard) IsLogicalShard() bool {
	return self.Ref != 0
}

func (self *dbShard) Migrate(migrationsPath string) error {
	if self.Conn == nil {
		return fmt.Errorf("shard %d is not connected", self.ID)
	}

	// Set search_path to the shard's schema before running migrations
	_, err := self.Conn.DB.Exec(fmt.Sprintf("SET search_path TO %s", self.Schema))
	if err != nil {
		return fmt.Errorf("failed to set search_path for shard %d: %w", self.ID, err)
	}

	driver, err := postgres.WithInstance(self.Conn.DB, &postgres.Config{
		SchemaName: self.Schema,
	})
	if err != nil {
		return fmt.Errorf("failed to create migration driver for shard %d: %w", self.ID, err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", migrationsPath),
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance for shard %d: %w", self.ID, err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations for shard %d: %w", self.ID, err)
	}

	return nil
}
