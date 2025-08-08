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

func (self *dbShard) JDBC() (string, error) {
	if self.IsLogicalShard() {
		return "", ErrLogicalShard
	}

	query := []string{
		fmt.Sprintf("user=%s", self.Username),
		"connectTimeout=30",
		"charSet=UTF-8",
	}
	if self.Password != "" {
		query = append(query, fmt.Sprintf("password=%s", self.Password))
	}

	queryString := strings.Join(query, "&")

	return fmt.Sprintf(
		"jdbc:postgresql://%s:%d/%s?%s",
		self.Host, self.Port, self.Database, queryString,
	), nil
}

func (self *dbShard) Connect() error {
	jdbc, err := self.JDBC()
	if err != nil {
		return err
	}

	// Open connection
	conn, err := dbr.Open("postgres", jdbc, nil)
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
	_, err := session.Exec(fmt.Sprintf("SET search_path TO %s, public", self.Schema))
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
