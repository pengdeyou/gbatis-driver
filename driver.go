// Package driver 是 gbatis 的数据库驱动与方言集合。
//
// 与核心库（gitee.com/gbatis/gbatis/v2）的关系：
// 依赖方向 driver → core，单向无循环。
//
//	import (
//	    "gitee.com/gbatis/gbatis/v2"
//	    "gitee.com/gbatis/gbatis-driver/v2/clickhouse"
//	    "gitee.com/gbatis/gbatis-driver/v2/mongo"
//	)
package driver

import (
	"fmt"

	"gitee.com/gbatis/gbatis/v2"

	"gitee.com/gbatis/gbatis-driver/v2/clickhouse"
	"gitee.com/gbatis/gbatis-driver/v2/domestic"
	"gitee.com/gbatis/gbatis-driver/v2/oracle"
	"gitee.com/gbatis/gbatis-driver/v2/sqlserver"
)

// DialectFor 按数据库名返回对应方言。
//
//	driver.DialectFor("clickhouse")  → clickhouse.Dialect{}
//	driver.DialectFor("tidb")        → domestic.TiDB
//	driver.DialectFor("kingbase")    → domestic.KingBase{}
func DialectFor(name string) (gbatis.Dialect, error) {
	switch name {
	case "mysql":
		return gbatis.MySQLDialect{}, nil
	case "postgres", "postgresql", "pgx", "pq":
		return gbatis.PostgresDialect{}, nil
	case "sqlite", "sqlite3":
		return gbatis.SQLiteDialect{}, nil
	case "clickhouse":
		return clickhouse.Dialect{}, nil
	case "sqlserver", "mssql":
		return sqlserver.Dialect{}, nil
	case "oracle":
		return oracle.Dialect{}, nil
	case "dm":
		return domestic.DM{}, nil
	case "kingbase", "kingbase8":
		return domestic.KingBase{}, nil
	case "opengauss", "gaussdb":
		return domestic.GaussDB{}, nil
	case "oceanbase":
		return domestic.OceanBase, nil
	case "tidb":
		return domestic.TiDB, nil
	case "sequoiadb":
		return domestic.SequoiaDB, nil
	case "tql":
		return domestic.TQL, nil
	case "gbase":
		return domestic.GBase, nil
	}
	return nil, fmt.Errorf("gbatis-driver: 不支持的数据库 %q", name)
}

// DriverName 返回数据库对应的推荐 Go 驱动名。
func DriverName(name string) (string, error) {
	switch name {
	case "mysql", "oceanbase", "tidb", "sequoiadb", "tql", "gbase":
		return "mysql", nil
	case "postgres", "postgresql", "pgx", "kingbase", "kingbase8", "opengauss", "gaussdb":
		return "postgres", nil
	case "sqlite", "sqlite3":
		return "sqlite", nil
	case "clickhouse":
		return "clickhouse", nil
	case "sqlserver", "mssql":
		return "sqlserver", nil
	case "oracle":
		return "oracle", nil
	case "dm":
		return "dm", nil
	}
	return "", fmt.Errorf("gbatis-driver: 不支持的数据库 %q", name)
}

// Open 按数据库名打开连接，自动选择方言与驱动名。
//
//	engine, err := driver.Open("clickhouse", dsn)
func Open(database, dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	d, err := DialectFor(database)
	if err != nil {
		return nil, err
	}
	drv, err := DriverName(database)
	if err != nil {
		return nil, err
	}
	all := append([]gbatis.Option{gbatis.WithDialect(d)}, opts...)
	return gbatis.Open(drv, dsn, all...)
}

// Supported 列出所有支持的数据库名。
func Supported() []string {
	return []string{
		"mysql", "postgres", "sqlite", "clickhouse", "sqlserver", "oracle",
		"dm", "kingbase", "opengauss", "gaussdb", "oceanbase", "tidb",
		"sequoiadb", "tql", "gbase",
	}
}
