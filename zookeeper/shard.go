package zookeeper

import (
	"fmt"

	dbr "github.com/gocraft/dbr/v2"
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

func (self *dbShard) Connect() error {
	if self.Ref != 0 {
		return RefConnection
	}

	// Build connection string
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		self.Host, self.Port, self.Username, self.Password, self.Database,
	)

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
	if self.Ref != 0 || self.Conn == nil {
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
