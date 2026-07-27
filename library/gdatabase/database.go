package gdatabase

import (
	"crypto/tls"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"comx.com/golang-base-project/library/cert"
	"github.com/go-sql-driver/mysql"
	"github.com/pkg/errors"
	gorm_mysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	// import mysql
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	// import file
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

var (
	globalDb = atomic.Value{}

	delegateDb sync.Once
)

func GetDatabase() *gorm.DB {
	db, ok := globalDb.Load().(*gorm.DB)
	if !ok {
		log.Panic("Not setup Gorm Database client")
	}
	return db
}

func InitDB(cfg MySQLConfig) (*gorm.DB, error) {
	if cfg.WithCert {
		db, err := newDBWithCert(cfg)
		if err != nil {
			return nil, errors.Wrap(err, "error connect db")
		}
		delegateDb.Do(func() { globalDb.Store(db) })
		return db, nil
	}

	db, err := newDB(cfg)
	if err != nil {
		return nil, errors.Wrap(err, "error connect db")
	}
	delegateDb.Do(func() { globalDb.Store(db) })
	return db, nil
}

func newDBWithCert(dbCfg MySQLConfig) (*gorm.DB, error) {
	err := RegisterCert(dbCfg)

	// Init db
	//db, err := gorm.Open(gorm_mysql.Open(dbCfg.DSN()), &gorm.Config{
	//	Logger: gorm_log.Default.LogMode(gorm_logger.Info),
	//})
	db, err := gorm.Open(gorm_mysql.Open(dbCfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(getLogLevel(dbCfg.LogLevel)),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(dbCfg.MAXIdleConn)
	sqlDB.SetMaxOpenConns(dbCfg.MaxConn)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

func newDB(dbCfg MySQLConfig) (*gorm.DB, error) {
	dbConn, err := gorm.Open(gorm_mysql.Open(dbCfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(getLogLevel(dbCfg.LogLevel)),
	})
	if err != nil {
		return nil, err
	}

	return dbConn, nil
}

func RegisterCert(dbCfg MySQLConfig) error {
	var rootCertPool, err = cert.GetRootCertPool()
	if err != nil {
		return errors.Wrap(err, "error get cert root poll")
	}

	err = mysql.RegisterTLSConfig("custom", &tls.Config{
		ServerName: dbCfg.Host,
		RootCAs:    rootCertPool,
	})
	return nil
}

func getLogLevel(logLevel string) logger.LogLevel {
	switch logLevel {
	case "SILENT":
		return logger.Silent
	case "INFO", "DEBUG":
		return logger.Info
	case "ERROR":
		return logger.Error
	case "WARN":
		return logger.Warn
	}

	return logger.Error
}
