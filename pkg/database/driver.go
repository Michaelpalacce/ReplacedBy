package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type DriverOptions struct {
	// Required
	username string
	password string
	dbName   string

	// Optional
	host            string
	port            uint16
	connMaxLifetime time.Duration
	maxOpenConns    int
	maxIdleConns    int
}

// DSN generates the connection string for thte database
// @WARN: host is surrounded by tcp() intentionally. Read: https://github.com/go-sql-driver/mysql/issues/427
func (o *DriverOptions) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", o.username, o.password, o.host, o.port, o.dbName)
}

// =================== OPTIONS ===================

// DriverOption is the options definition
type DriverOption func(*DriverOptions)

func WithPort(port uint16) DriverOption {
	return func(do *DriverOptions) {
		do.port = port
	}
}

func WithUsername(username string) DriverOption {
	return func(do *DriverOptions) {
		do.username = username
	}
}

func WithPassword(password string) DriverOption {
	return func(do *DriverOptions) {
		do.password = password
	}
}

func WithHost(host string) DriverOption {
	return func(do *DriverOptions) {
		do.host = host
	}
}

func WithDBName(dbName string) DriverOption {
	return func(do *DriverOptions) {
		do.dbName = dbName
	}
}

func WithConnMaxLifetime(connMaxLifetime time.Duration) DriverOption {
	return func(do *DriverOptions) {
		do.connMaxLifetime = connMaxLifetime
	}
}

func WithMaxOpenConns(maxOpenConns int) DriverOption {
	return func(do *DriverOptions) {
		do.maxOpenConns = maxOpenConns
	}
}

func WithMaxIdleConns(maxIdleConns int) DriverOption {
	return func(do *DriverOptions) {
		do.maxIdleConns = maxIdleConns
	}
}

// =================== OPTIONS ===================

// =================== Validation And Defaults ===================

var (
	defaultPort            = 3306
	defaultHost            = "127.0.0.1"
	defaultMaxIdleConns    = 10
	defaultMaxOpenConns    = 10
	defaultConnMaxLifetime = time.Minute * 3
)

func (o *DriverOptions) setOptionsWithDefaults(driverOptions ...DriverOption) {
	for _, opt := range driverOptions {
		opt(o)
	}

	if o.port == 0 {
		o.port = uint16(defaultPort)
	}

	if o.host == "" {
		o.host = defaultHost
	}

	if o.maxIdleConns == 0 {
		o.maxIdleConns = defaultMaxIdleConns
	}

	if o.maxOpenConns == 0 {
		o.maxOpenConns = defaultMaxOpenConns
	}

	if o.connMaxLifetime == 0 {
		o.connMaxLifetime = defaultConnMaxLifetime
	}
}

func (o *DriverOptions) validate() error {
	if o.username == "" {
		return errors.New("database username is required")
	}
	if o.password == "" {
		return errors.New("database password is required")
	}
	if o.dbName == "" {
		return errors.New("database name is required")
	}

	return nil
}

// =================== Validation And Defaults ===================

var db *sql.DB

// Open will open a new connection for you.
// @WARN: consecutive calls will ignore options passed and return the driver instead
func Open(driverOptions ...DriverOption) (*sql.DB, error) {
	if db != nil {
		return db, nil
	}

	opts := &DriverOptions{}
	opts.setOptionsWithDefaults(driverOptions...)

	if err := opts.validate(); err != nil {
		return nil, fmt.Errorf("error validating database driver options: %w", err)
	}

	dbDriver, err := sql.Open("mysql", opts.DSN())
	if err != nil {
		return nil, fmt.Errorf("error creating database driver: %w", err)
	}

	dbDriver.SetConnMaxLifetime(opts.connMaxLifetime)
	dbDriver.SetMaxOpenConns(opts.maxOpenConns)
	dbDriver.SetMaxIdleConns(opts.maxIdleConns)

	// Init
	db = dbDriver
	// Init

	return dbDriver, nil
}

// Driver returns the same instance of the sql driver every time.
// @NOTE: Make sure to call `driver.Open` first
func Driver() (*sql.DB, error) {
	if db == nil {
		return nil, fmt.Errorf("error fetching driver. Configure first with `Open`")
	}

	return db, nil
}

// Close will close the driver instance as well as set it's pointer to nil, so you can re-open if needed
func Close() error {
	if db == nil {
		return fmt.Errorf("error closing driver: Not initialized")
	}
	err := db.Close()
	db = nil

	return err
}
