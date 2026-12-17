package driver

import (
	"strings"
	"testing"

	"gitee.com/gbatis/gbatis/v2"

	"gitee.com/gbatis/gbatis-driver/v2/clickhouse"
	"gitee.com/gbatis/gbatis-driver/v2/domestic"
	"gitee.com/gbatis/gbatis-driver/v2/oracle"
	"gitee.com/gbatis/gbatis-driver/v2/sqlserver"
)

func TestDialectFor(t *testing.T) {
	cases := map[string]string{
		"mysql":      "mysql",
		"postgres":   "postgres",
		"sqlite":     "sqlite",
		"clickhouse": "clickhouse",
		"sqlserver":  "sqlserver",
		"oracle":     "oracle",
		"dm":         "dm",
		"kingbase":   "kingbase",
		"opengauss":  "gaussdb",
		"oceanbase":  "oceanbase",
		"tidb":       "tidb",
	}
	for db, want := range cases {
		d, err := DialectFor(db)
		if err != nil {
			t.Errorf("DialectFor(%s) 失败: %v", db, err)
			continue
		}
		if d.Name() != want {
			t.Errorf("DialectFor(%s).Name() = %s, 期望 %s", db, d.Name(), want)
		}
	}
	if _, err := DialectFor("unknown-db"); err == nil {
		t.Error("未知数据库应报错")
	}
}

func TestDriverName(t *testing.T) {
	cases := map[string]string{
		"mysql":     "mysql",
		"tidb":      "mysql",
		"oceanbase": "mysql",
		"postgres":  "postgres",
		"kingbase":  "postgres",
		"sqlite":    "sqlite",
		"clickhouse": "clickhouse",
	}
	for db, want := range cases {
		got, err := DriverName(db)
		if err != nil {
			t.Errorf("DriverName(%s) 失败: %v", db, err)
			continue
		}
		if got != want {
			t.Errorf("DriverName(%s) = %s, 期望 %s", db, got, want)
		}
	}
}

func TestDialect_AllImplementInterface(t *testing.T) {
	dialects := []gbatis.Dialect{
		gbatis.MySQLDialect{},
		gbatis.PostgresDialect{},
		gbatis.SQLiteDialect{},
		clickhouse.Dialect{},
		sqlserver.Dialect{},
		oracle.Dialect{},
		domestic.DM{},
		domestic.KingBase{},
		domestic.GaussDB{},
		domestic.OceanBase,
		domestic.TiDB,
	}
	for _, d := range dialects {
		if d.Name() == "" {
			t.Errorf("%T 方言名为空", d)
		}
		if d.Quote("a b") == "" {
			t.Errorf("%T 标识符引用异常", d)
		}
		if d.MaxParams() <= 0 {
			t.Errorf("%T 参数上限异常", d)
		}
		if d.Placeholder(1) == "" {
			t.Errorf("%T 占位符异常", d)
		}
	}
}

func TestClickHouse_BuildCreateTable(t *testing.T) {
	type Event struct {
		ID        uint64 `gbatis:"column:id;primaryKey"`
		Name      string `gbatis:"column:name"`
		CreatedAt int64  `gbatis:"column:created_at"`
	}
	sql, err := clickhouse.BuildCreateTable(&Event{}, clickhouse.TableOptions{
		Engine:      "ReplacingMergeTree",
		OrderBy:     "id",
		PartitionBy: "toYYYYMM(created_at)",
		TTL:         "created_at + INTERVAL 30 DAY",
	})
	if err != nil {
		t.Fatalf("生成建表语句失败: %v", err)
	}
	for _, want := range []string{
		"CREATE TABLE IF NOT EXISTS `events`",
		"`id` UInt64",
		"`name` String",
		"ENGINE = ReplacingMergeTree",
		"PARTITION BY toYYYYMM(created_at)",
		"ORDER BY id",
		"TTL created_at + INTERVAL 30 DAY",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("建表语句缺少 %q:\n%s", want, sql)
		}
	}
}

func TestClickHouse_BuildCreateTableDefaults(t *testing.T) {
	type Log struct {
		ID   uint64 `gbatis:"column:id;primaryKey"`
		Msg  string `gbatis:"column:msg"`
	}
	sql, err := clickhouse.BuildCreateTable(&Log{}, clickhouse.TableOptions{})
	if err != nil {
		t.Fatalf("生成建表语句失败: %v", err)
	}
	if !strings.Contains(sql, "ENGINE = ReplacingMergeTree") {
		t.Errorf("默认引擎应为 ReplacingMergeTree:\n%s", sql)
	}
	if !strings.Contains(sql, "ORDER BY (`id`)") {
		t.Errorf("默认排序键应取主键:\n%s", sql)
	}
}

func TestSQLServer_LimitClause(t *testing.T) {
	d := sqlserver.Dialect{}
	if got := d.LimitClause(10, 20); got != "OFFSET 20 ROWS FETCH NEXT 10 ROWS ONLY" {
		t.Errorf("SQL Server 分页错误: %s", got)
	}
	if got := d.Quote("a]b"); got != "[a]]b]" {
		t.Errorf("SQL Server 引用错误: %s", got)
	}
}

func TestDomestic_MySQLCompat(t *testing.T) {
	if domestic.OceanBase.Name() != "oceanbase" {
		t.Errorf("OceanBase 方言名错误: %s", domestic.OceanBase.Name())
	}
	if domestic.TiDB.MaxParams() != 900 {
		t.Errorf("TiDB 参数上限错误: %d", domestic.TiDB.MaxParams())
	}
	kb := domestic.KingBase{}
	if got := kb.Placeholder(3); got != "$3" {
		t.Errorf("金仓占位符错误: %s", got)
	}
}

func TestSupported(t *testing.T) {
	list := Supported()
	if len(list) < 10 {
		t.Errorf("支持的数据库数量偏少: %d", len(list))
	}
	// 每个都应能解析出方言与驱动
	for _, db := range list {
		if _, err := DialectFor(db); err != nil {
			t.Errorf("%s 缺少方言: %v", db, err)
		}
		if _, err := DriverName(db); err != nil {
			t.Errorf("%s 缺少驱动名: %v", db, err)
		}
	}
}
