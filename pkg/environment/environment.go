// Package environment is responsible for parsing env variables and holding them in a struct
package environment

import (
	"fmt"
	"os"
	"strconv"
)

type Environment struct {
	MySQLUser         string
	MySQLPassword     string
	MySQLRootPassword string
	MySQLDatabase     string
	MySQLPort         uint16
	MySQLHostname     string

	Port uint16
}

// NewEnvironment will parse the environment variables and return a struct
func NewEnvironment() (*Environment, error) {
	env := &Environment{}

	// Helper to reduce boilerplate for required strings
	getRequired := func(key string) (string, error) {
		val := os.Getenv(key)
		if val == "" {
			return "", fmt.Errorf("could not retrieve `%s` from environment", key)
		}
		return val, nil
	}

	var err error

	if env.MySQLUser, err = getRequired("MYSQL_USER"); err != nil {
		return nil, err
	}

	if env.MySQLPassword, err = getRequired("MYSQL_PASSWORD"); err != nil {
		return nil, err
	}

	if env.MySQLRootPassword, err = getRequired("MYSQL_ROOT_PASSWORD"); err != nil {
		return nil, err
	}

	if env.MySQLDatabase, err = getRequired("MYSQL_DATABASE"); err != nil {
		return nil, err
	}

	if env.MySQLHostname, err = getRequired("MYSQL_HOSTNAME"); err != nil {
		return nil, err
	}

	mysqlPortStr := os.Getenv("MYSQL_PORT")
	if mysqlPortStr == "" {
		return nil, fmt.Errorf("could not retrieve `MYSQL_PORT` from environment")
	}

	mysqlPort, err := strconv.ParseUint(mysqlPortStr, 10, 16)
	if err != nil {
		return nil, fmt.Errorf("invalid `MYSQL_PORT`: %w", err)
	}
	env.MySQLPort = uint16(mysqlPort)

	portStr := os.Getenv("PORT")
	if portStr == "" {
		return nil, fmt.Errorf("could not retrieve `PORT` from environment")
	}

	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		return nil, fmt.Errorf("invalid `PORT`: %w", err)
	}
	env.Port = uint16(port)

	return env, nil
}
