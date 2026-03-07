package db

import (
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

func Init(dsn string, level logger.LogLevel) (*gorm.DB, error) {

    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(level),
    })

    return db, err
}
