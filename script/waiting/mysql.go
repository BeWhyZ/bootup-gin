package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	for {
		e, err := gorm.Open(mysql.Open(getDSN("")), &gorm.Config{})
		if err == nil && e != nil {
			err = e.WithContext(ctx).Exec("select 1").Error
			if err == nil {
				sqlDB, err := e.DB()
				if err == nil {
					sqlDB.Close()
				}
				return
			}
		}
		fmt.Println(err)
		select {
		case <-ticker.C:
			fmt.Println("ticker")
		case <-ctx.Done():
			os.Exit(1)
		}
	}
}

// getDSN get dsn string
func getDSN(name string) string {
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?loc=Local&charset=utf8mb4",
		getenvFromOs("DB_USERNAME", "root"),
		getenvFromOs("DB_PASSWORD", "root"),
		getenvFromOs("DB_ADDR", "localhost:3306"),
		name)
}

// getenvFromOs get value from os env, if not exist, return default value
func getenvFromOs(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
