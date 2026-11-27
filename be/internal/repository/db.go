// Package repository chứa toàn bộ SQL (MySQL).
package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Open mở pool kết nối MySQL. Một số tham số DSN được ép bật vì code phụ thuộc vào chúng:
//   - ParseTime: scan DATETIME vào time.Time
//   - ClientFoundRows: RowsAffected đếm dòng "khớp WHERE" thay vì dòng "thực sự đổi",
//     để UPDATE với giá trị y hệt vẫn được coi là tìm thấy (tránh 404 nhầm).
func Open(dsn string) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	cfg.ParseTime = true
	cfg.ClientFoundRows = true
	cfg.Loc = time.UTC
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["charset"] = "utf8mb4"

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	return db, nil
}

// Mã lỗi MySQL hay gặp.
const (
	errDupEntry      = 1062
	errRowIsReferred = 1451
)

func isMySQLErr(err error, code uint16) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == code
}

func nullStr(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}
