package svc

import (
	"log"
	"os"
	"path/filepath"
	"plan/assets"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type ServiceContext struct {
	db *gorm.DB
}

var ctx ServiceContext

func init() {
	const dbFileName = "database.sqlite"
	var file *os.File

	exePath, err := os.Executable()
	if err != nil {
		log.Fatalf("failed to get executable path: %v", err)
	}

	exeDir := filepath.Dir(exePath)
	dbPath := filepath.Join(exeDir, dbFileName)

	log.Printf("try to connect to database: %s", dbPath)

	if _, err = os.Stat(dbPath); os.IsNotExist(err) {
		log.Println("database is not existed，try to create db file...")

		file, err = os.Create(dbPath)
		if err != nil {
			log.Fatalf("failed to create db file: %v", err)
		}
		defer func(file *os.File) {
			err = file.Close()
			if err != nil {
				log.Fatalf("close file failed: %v", err)
			}
		}(file)

		_, err = file.Write(assets.SqliteDBFile)
		if err != nil {
			log.Fatalf("failed to init sqlite: %v", err)
		}
		log.Println("init sqlite success")
	} else if err != nil {
		log.Fatalf("failed to check sql status: %v", err)
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect to sqlite failed: %v", err)
	}

	log.Println("sqlite init success")
	ctx = ServiceContext{db: db}
}

func GetDB() *gorm.DB {
	return ctx.db
}
