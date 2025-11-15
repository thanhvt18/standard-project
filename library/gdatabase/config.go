package gdatabase

import (
	"fmt"
	"net/url"
)

// DBConfig used to set config for database.
type DBConfig interface {
	String() string
	DSN() string
}

// Config used to set base config for all database types.
type Config struct {
	Host        string `json:"host" mapstructure:"host" yaml:"host"`
	Database    string `json:"database" mapstructure:"database" yaml:"database"`
	Port        int    `json:"port" mapstructure:"port" yaml:"port"`
	Username    string `json:"username" mapstructure:"username" yaml:"username"`
	Password    string `json:"password" mapstructure:"password" yaml:"password"`
	Options     string `json:"options" mapstructure:"options" yaml:"options"`
	WithCert    bool   `json:"with_cert" mapstructure:"with_cert" yaml:"with_cert"`
	MaxConn     int    `json:"max_conn"  mapstructure:"max_conn" yaml:"max_conn"`
	MAXIdleConn int    `json:"max_idle_conn"  mapstructure:"max_idle_conn" yaml:"max_idle_conn"`
	LogLevel    string `json:"log_level" mapstructure:"log_level" yaml:"log_level"`
}

// DSN returns the Domain Source Name.
func (c Config) DSN() string {
	options := c.Options
	if options != "" {
		if options[0] != '?' {
			options = "?" + options
		}
	}
	var dns = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s%s",
		c.Username,
		url.QueryEscape(c.Password),
		c.Host,
		c.Port,
		c.Database,
		options)

	if c.WithCert {
		dns = dns + "&tls=custom"
	}

	return dns
}

func (c PostgreSQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@%s:%d/%s%s", c.Username, url.QueryEscape(c.Password), c.Host, c.Port, c.Database, c.Options)
}

// MySQLConfig used to set config for MySQL.
type MySQLConfig struct {
	Config `mapstructure:",squash"`
}

// String returns MySQL connection URI.
func (c MySQLConfig) String() string {
	return fmt.Sprintf("mysql://%s", c.DSN())
}

// PostgreSQLConfig used to set config for Postgres.
type PostgreSQLConfig struct {
	Config `mapstructure:",squash"`
}

// String returns Postgres connection URI.
func (c PostgreSQLConfig) String() string {
	return fmt.Sprintf("postgresql://%s", c.DSN())
}

// PostgresSQLDefaultConfig returns default config for mysql, usually use on development.
func PostgresSQLDefaultConfig() PostgreSQLConfig {
	return PostgreSQLConfig{Config{
		Host:     "127.0.0.1",
		Port:     5432,
		Database: "customer",
		Username: "root",
		Password: "1",
		Options:  "",
		LogLevel: "ERROR",
	}}
}

// MySQLDefaultConfig returns default config for mysql, usually use on development.
func MySQLDefaultConfig() MySQLConfig {
	return MySQLConfig{Config: Config{
		Host:        "127.0.0.1",
		Port:        3306,
		Database:    "customer",
		Username:    "root",
		Password:    "1",
		Options:     "?parseTime=true",
		WithCert:    true,
		MAXIdleConn: 10,
		MaxConn:     100,
		LogLevel:    "ERROR",
	},
	}
}
