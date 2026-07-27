package migrate

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
	"time"

	"comx.com/golang-base-project/library/gdatabase"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/urfave/cli/v2"

	migrateV4 "github.com/golang-migrate/migrate/v4"
	// import mysql
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	// import posgres
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	// import file
	_ "github.com/golang-migrate/migrate/v4/source/file"
	// import go_bindata
	_ "github.com/golang-migrate/migrate/v4/source/go_bindata"

	_ "github.com/go-sql-driver/mysql"

	"go.uber.org/zap"
)

const versionTimeFormat = "20060102150405"

func CliCommand(sourceURL string, cfg gdatabase.MySQLConfig) []*cli.Command {
	// Migration should always run on development mode
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}

	return []*cli.Command{
		{
			Name:  "up",
			Usage: "lift migration up to date",
			Action: func(c *cli.Context) error {
				logger.Info("--- Start migrate database ---", zap.String("database", cfg.Database))
				m, err := newDbConnection(sourceURL, cfg, logger)
				if err != nil {
					logger.Fatal("Error create migration", zap.Error(err))
				}

				logger.Info("migration up")
				if err := m.Up(); err != nil && err != migrateV4.ErrNoChange {
					logger.Fatal(err.Error())
				}
				return err
			},
		},
		{
			Name:  "down",
			Usage: "step down migration by N(int)",
			Action: func(c *cli.Context) error {
				logger.Info("--- Start migrate database ---", zap.String("database", cfg.Database))
				m, err := newDbConnection(sourceURL, cfg, logger)
				if err != nil {
					logger.Fatal("Error create migration", zap.Error(err))
				}

				down, err := strconv.Atoi(c.Args().Get(0))
				if err != nil {
					logger.Fatal("rev should be a number", zap.Error(err))
				}

				logger.Info("migration down", zap.Int("down", -down))
				if err := m.Steps(-down); err != nil {
					logger.Fatal(err.Error())
				}
				return err
			},
		},
		{
			Name:  "force",
			Usage: "Enforce dirty migration with verion (int)",
			Action: func(c *cli.Context) error {
				logger.Info("--- Start migrate database ---", zap.String("database", cfg.Database))
				m, err := newDbConnection(sourceURL, cfg, logger)
				if err != nil {
					logger.Fatal("Error create migration", zap.Error(err))
				}

				ver, err := strconv.Atoi(c.Args().Get(0))
				if err != nil {
					logger.Fatal("rev should be a number", zap.Error(err))
				}

				logger.Info("force", zap.Int("ver", ver))

				if err := m.Force(ver); err != nil {
					logger.Fatal(err.Error())
				}
				return err
			},
		},
		{
			Name: "create",
			Action: func(c *cli.Context) error {
				logger.Info("--- Start migrate database ---", zap.String("database", cfg.Database))
				folder := strings.ReplaceAll(sourceURL, "file://", "")
				now := time.Now()
				ver := now.Format(versionTimeFormat)
				name := strings.Join(c.Args().Slice(), "-")

				up := fmt.Sprintf("%s/%s_%s.up.sql", folder, ver, name)
				down := fmt.Sprintf("%s/%s_%s.down.sql", folder, ver, name)

				logger.Info("create migration", zap.String("name", name))
				logger.Info("up script", zap.String("up", up))
				logger.Info("down script", zap.String("down", up))

				if err := ioutil.WriteFile(up, []byte{}, 0600); err != nil {
					logger.Fatal("Create migration up error", zap.Error(err))
				}
				if err := ioutil.WriteFile(down, []byte{}, 0600); err != nil {
					logger.Fatal("Create migration down error", zap.Error(err))
				}
				return nil
			},
		},
	}
}

func newDbConnection(sourceURL string, cfg gdatabase.MySQLConfig, logger *zap.Logger) (*migrateV4.Migrate, error) {
	if err := gdatabase.RegisterCert(cfg); err != nil {
		return nil, err
	}

	db, err := sql.Open("mysql", cfg.DSN()+"&multiStatements=true")
	if err != nil {
		return nil, err
	}
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return nil, err
	}

	m, err := migrateV4.NewWithDatabaseInstance(sourceURL, cfg.Database, driver)
	if err != nil {
		logger.Fatal("Error create migration", zap.Error(err))
	}
	return m, err
}
