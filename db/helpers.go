// Copyright (c) 2026 xbt. All rights reserved.
// Godeniter is licensed under the GNU General Public License v3.0 (GPL-3.0).
// See LICENSE file in the project root for full license information.

package db

import (
	"fmt"
	"strings"
	"time"
)

// NormalizeDriver 规范化数据库驱动名称（小写去空格，空值默认回退为 "sqlite"）。
func NormalizeDriver(driver string) string {
	d := strings.ToLower(strings.TrimSpace(driver))
	if d == "" {
		return "sqlite"
	}
	return d
}

// IsMySQLDriver 判断驱动名是否为 MySQL / MariaDB。
func IsMySQLDriver(driver string) bool {
	return NormalizeDriver(driver) == "mysql"
}

// IsSQLiteDriver 判断驱动名是否为 SQLite（含 sqlite / sqlite3）。
func IsSQLiteDriver(driver string) bool {
	d := NormalizeDriver(driver)
	return d == "sqlite" || d == "sqlite3"
}

// DriverName 返回当前连接池所使用的规范化驱动名称。
func (db *DB) DriverName() string {
	if db == nil {
		return ""
	}
	return NormalizeDriver(db.driverName)
}

// IsMySQL 判断当前连接池是否运行在 MySQL 驱动下。
func (db *DB) IsMySQL() bool {
	return db != nil && IsMySQLDriver(db.driverName)
}

// IsSQLite 判断当前连接池是否运行在 SQLite 驱动下。
func (db *DB) IsSQLite() bool {
	return db != nil && IsSQLiteDriver(db.driverName)
}

// SetTablePrefix 设置当前连接实例的表前缀（如 "app_"、"typecho_"）。
func (db *DB) SetTablePrefix(prefix string) {
	if db == nil {
		return
	}
	db.tablePrefix = strings.TrimSpace(prefix)
}

// TablePrefix 返回当前连接实例的表前缀。
func (db *DB) TablePrefix() string {
	if db == nil {
		return ""
	}
	return db.tablePrefix
}

// PrefixTable 为裸表名附加当前实例的表前缀；若表名已包含该前缀则原样返回。
func (db *DB) PrefixTable(name string) string {
	if db == nil || db.tablePrefix == "" {
		return name
	}
	if strings.HasPrefix(name, db.tablePrefix) {
		return name
	}
	return db.tablePrefix + name
}

// SQL 将通用 SQL 中的 {prefix} 占位符替换为当前实例表前缀，并按实例驱动自动转换方言语法。
// 当底层为 MySQL 驱动时，自动将双引号保留字（"order"、"group"）转为反引号，并将 INSERT OR IGNORE 转为 INSERT IGNORE。
func (db *DB) SQL(query string) string {
	q := strings.ReplaceAll(query, "{prefix}", db.TablePrefix())
	if db != nil && db.IsMySQL() {
		q = strings.ReplaceAll(q, `"order"`, "`order`")
		q = strings.ReplaceAll(q, `"group"`, "`group`")
		q = strings.ReplaceAll(q, "INSERT OR IGNORE INTO", "INSERT IGNORE INTO")
	}
	return q
}

// EnsureMySQLDSNParams 自动为 MySQL DSN 补齐 charset=utf8mb4 参数，避免 Emoji 与 4 字节字符截断。
func EnsureMySQLDSNParams(dsn string) string {
	if dsn == "" || strings.Contains(strings.ToLower(dsn), "charset=") {
		return dsn
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&charset=utf8mb4"
	}
	return dsn + "?charset=utf8mb4"
}

// BuildMySQLDSN 根据连接要素拼装标准 go-sql-driver/mysql DSN（默认端口 3306，自动附带 charset=utf8mb4）。
func BuildMySQLDSN(host, port, user, password, dbName string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		host = "127.0.0.1"
	}
	port = strings.TrimSpace(port)
	if port == "" {
		port = "3306"
	}
	user = strings.TrimSpace(user)
	dbName = strings.TrimSpace(dbName)

	var auth string
	if password != "" {
		auth = fmt.Sprintf("%s:%s", user, password)
	} else {
		auth = user
	}
	return fmt.Sprintf("%s@tcp(%s:%s)/%s?charset=utf8mb4", auth, host, port, dbName)
}

// MaskDSN 对数据库连接串中的密码进行脱敏处理，便于安全输出到日志或界面。
// SQLite 本地文件路径保持原样返回。
func MaskDSN(driver, dsn string) string {
	if IsSQLiteDriver(driver) || dsn == "" {
		return dsn
	}
	// 处理标准 URL 形式（如 postgres://user:pass@host/db）
	if schemeIdx := strings.Index(dsn, "://"); schemeIdx >= 0 {
		rest := dsn[schemeIdx+3:]
		atIdx := strings.LastIndex(rest, "@")
		if atIdx <= 0 {
			return dsn
		}
		userPass := rest[:atIdx]
		colonIdx := strings.Index(userPass, ":")
		if colonIdx < 0 {
			return dsn
		}
		return dsn[:schemeIdx+3] + userPass[:colonIdx+1] + "***" + rest[atIdx:]
	}
	// 处理 MySQL DSN 形式（user:pass@tcp(host:port)/db）
	atIdx := strings.LastIndex(dsn, "@")
	if atIdx <= 0 {
		return dsn
	}
	userPass := dsn[:atIdx]
	colonIdx := strings.Index(userPass, ":")
	if colonIdx < 0 {
		return dsn
	}
	return userPass[:colonIdx+1] + "***" + dsn[atIdx:]
}

// ConfigurePool 根据当前连接池的驱动类型自适应配置连接池参数。
// 对于 MySQL，若 maxOpen/maxIdle 为 <=1（常见于沿用 SQLite 默认值），自动提升为 20/10 避免并发瓶颈。
func (db *DB) ConfigurePool(maxOpen, maxIdle, maxLifetimeSec int) {
	if db == nil || db.DB == nil {
		return
	}
	ConfigurePool(db, db.driverName, maxOpen, maxIdle, maxLifetimeSec)
}

// ConfigurePool 按指定驱动类型配置连接池参数。
func ConfigurePool(d *DB, driver string, maxOpen, maxIdle, maxLifetimeSec int) {
	if d == nil || d.DB == nil {
		return
	}
	if IsMySQLDriver(driver) {
		if maxOpen <= 1 {
			maxOpen = 20
		}
		if maxIdle <= 1 {
			maxIdle = 10
		}
	} else {
		if maxOpen <= 0 {
			maxOpen = 1
		}
		if maxIdle <= 0 {
			maxIdle = 1
		}
	}
	if maxLifetimeSec <= 0 {
		maxLifetimeSec = 300
	}
	d.SetMaxOpenConns(maxOpen)
	d.SetMaxIdleConns(maxIdle)
	d.SetConnMaxLifetime(time.Duration(maxLifetimeSec) * time.Second)
}
