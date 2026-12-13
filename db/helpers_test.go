// Copyright (c) 2026 xbt. All rights reserved.
// Godeniter is licensed under the GNU General Public License v3.0 (GPL-3.0).
// See LICENSE file in the project root for full license information.

package db

import (
	"database/sql"
	"database/sql/driver"
	"testing"
)

type noopDriver struct{}

func (noopDriver) Open(string) (driver.Conn, error) { return noopConn{}, nil }

type noopConn struct{}

func (noopConn) Prepare(string) (driver.Stmt, error) { return nil, nil }
func (noopConn) Close() error                        { return nil }
func (noopConn) Begin() (driver.Tx, error)           { return nil, nil }

func TestDriverHelpers(t *testing.T) {
	if got := NormalizeDriver("  MySQL "); got != "mysql" {
		t.Fatalf("NormalizeDriver 异常: %q", got)
	}
	if got := NormalizeDriver(""); got != "sqlite" {
		t.Fatalf("空驱动应回退 sqlite，实际: %q", got)
	}
	if !IsMySQLDriver("MYSQL") || IsMySQLDriver("sqlite") {
		t.Errorf("IsMySQLDriver 判定异常")
	}
	if !IsSQLiteDriver("sqlite") || !IsSQLiteDriver("sqlite3") || IsSQLiteDriver("mysql") {
		t.Errorf("IsSQLiteDriver 判定异常")
	}

	var nilDB *DB
	if nilDB.DriverName() != "" || nilDB.IsMySQL() || nilDB.IsSQLite() {
		t.Errorf("nil *DB 辅助方法应安全返回空/false")
	}
	d := &DB{driverName: "mysql"}
	if d.DriverName() != "mysql" || !d.IsMySQL() || d.IsSQLite() {
		t.Errorf("DB 实例方法判定异常")
	}
}

func TestMySQLDSNHelpers(t *testing.T) {
	if got := EnsureMySQLDSNParams("root:123@tcp(127.0.0.1:3306)/blog"); got != "root:123@tcp(127.0.0.1:3306)/blog?charset=utf8mb4" {
		t.Errorf("EnsureMySQLDSNParams(无参数) 异常: %s", got)
	}
	if got := EnsureMySQLDSNParams("root:123@tcp(127.0.0.1:3306)/blog?parseTime=true"); got != "root:123@tcp(127.0.0.1:3306)/blog?parseTime=true&charset=utf8mb4" {
		t.Errorf("EnsureMySQLDSNParams(已有参数) 异常: %s", got)
	}
	if got := EnsureMySQLDSNParams("root:123@tcp(127.0.0.1:3306)/blog?charset=utf8mb4"); got != "root:123@tcp(127.0.0.1:3306)/blog?charset=utf8mb4" {
		t.Errorf("EnsureMySQLDSNParams(已有charset) 异常: %s", got)
	}

	if got := BuildMySQLDSN("", "", "root", "secret", "godetype"); got != "root:secret@tcp(127.0.0.1:3306)/godetype?charset=utf8mb4" {
		t.Errorf("BuildMySQLDSN(默认主机端口) 异常: %s", got)
	}
	if got := BuildMySQLDSN("db.internal", "3307", "blog", "", "typecho"); got != "blog@tcp(db.internal:3307)/typecho?charset=utf8mb4" {
		t.Errorf("BuildMySQLDSN(空密码) 异常: %s", got)
	}
}

func TestMaskDSN(t *testing.T) {
	cases := []struct {
		driver, in, want string
	}{
		{"sqlite", "./data/app.db", "./data/app.db"},
		{"mysql", "root:s3cr3t@tcp(127.0.0.1:3306)/blog", "root:***@tcp(127.0.0.1:3306)/blog"},
		{"mysql", "root@tcp(127.0.0.1:3306)/blog", "root@tcp(127.0.0.1:3306)/blog"},
		{"postgres", "postgres://admin:p@ss@localhost:5432/app", "postgres://admin:***@localhost:5432/app"},
	}
	for _, c := range cases {
		if got := MaskDSN(c.driver, c.in); got != c.want {
			t.Errorf("MaskDSN(%q, %q) = %q, want %q", c.driver, c.in, got, c.want)
		}
	}
}

func TestConfigurePool(t *testing.T) {
	sql.Register("godeniter_noop_pool_test", noopDriver{})
	rawDB, err := sql.Open("godeniter_noop_pool_test", "")
	if err != nil {
		t.Fatalf("open noop driver failed: %v", err)
	}
	defer rawDB.Close()

	d := &DB{DB: rawDB, driverName: "sqlite"}
	d.ConfigurePool(0, 0, 0)
	if d.Stats().MaxOpenConnections != 1 {
		t.Errorf("SQLite 默认 MaxOpenConnections 应为 1，实际: %d", d.Stats().MaxOpenConnections)
	}

	ConfigurePool(d, "mysql", 1, 1, 0)
	if d.Stats().MaxOpenConnections != 20 {
		t.Errorf("MySQL 传入 1 应自动提升至 20，实际: %d", d.Stats().MaxOpenConnections)
	}

	ConfigurePool(d, "mysql", 64, 16, 600)
	if d.Stats().MaxOpenConnections != 64 {
		t.Errorf("MySQL 显式传入 64 应保持 64，实际: %d", d.Stats().MaxOpenConnections)
	}

	// nil 安全调用
	var nilDB *DB
	nilDB.ConfigurePool(10, 5, 60)
}

func TestTablePrefixAndSQL(t *testing.T) {
	var nilDB *DB
	nilDB.SetTablePrefix("ignored_")
	if nilDB.TablePrefix() != "" {
		t.Fatalf("nil *DB TablePrefix 应为空，实际: %q", nilDB.TablePrefix())
	}
	if got := nilDB.PrefixTable("posts"); got != "posts" {
		t.Fatalf("nil *DB PrefixTable 应原样返回，实际: %q", got)
	}
	if got := nilDB.SQL(`SELECT "order" FROM {prefix}posts`); got != `SELECT "order" FROM posts` {
		t.Fatalf("nil *DB SQL 异常: %q", got)
	}

	sqliteDB := &DB{driverName: "sqlite"}
	sqliteDB.SetTablePrefix("  godetype_ ")
	if sqliteDB.TablePrefix() != "godetype_" {
		t.Fatalf("SetTablePrefix 未去除空白: %q", sqliteDB.TablePrefix())
	}
	if got := sqliteDB.PrefixTable("contents"); got != "godetype_contents" {
		t.Fatalf("PrefixTable 异常: %q", got)
	}
	if got := sqliteDB.PrefixTable("godetype_contents"); got != "godetype_contents" {
		t.Fatalf("重复 PrefixTable 不应叠加前缀: %q", got)
	}

	rawSQL := `INSERT OR IGNORE INTO {prefix}users ("group", "order") VALUES ('editor', 1)`
	wantSQLite := `INSERT OR IGNORE INTO godetype_users ("group", "order") VALUES ('editor', 1)`
	if got := sqliteDB.SQL(rawSQL); got != wantSQLite {
		t.Fatalf("SQLite 方言 SQL 异常:\ngot:  %s\nwant: %s", got, wantSQLite)
	}

	// 多实例隔离验证：MySQL 实例使用不同前缀，互不干扰
	mysqlDB := &DB{driverName: "mysql"}
	mysqlDB.SetTablePrefix("typecho_")
	wantMySQL := "INSERT IGNORE INTO typecho_users (`group`, `order`) VALUES ('editor', 1)"
	if got := mysqlDB.SQL(rawSQL); got != wantMySQL {
		t.Fatalf("MySQL 方言 SQL 异常:\ngot:  %s\nwant: %s", got, wantMySQL)
	}
	if sqliteDB.TablePrefix() != "godetype_" {
		t.Fatalf("另一实例的表前缀不应受影响，实际: %q", sqliteDB.TablePrefix())
	}
}
