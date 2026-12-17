// Package domestic 提供国产数据库与 MySQL/PG 兼容数据库的方言支持。
//
// 覆盖：
//   - 达梦 DM（Oracle 语法族）
//   - 人大金仓 KingBase（PostgreSQL 语法族）
//   - openGauss / GaussDB（PostgreSQL 语法族）
//   - OceanBase（MySQL 语法族，Oracle 兼容模式另议）
//   - TiDB（MySQL 语法族）
//   - 巨杉 SequoiaDB（MySQL 语法族）
//   - 天穹 TQL（MySQL 语法族）
//   - 南大通用 GBase（MySQL/Oracle 语法族）
package domestic

import (
	"fmt"
	"strings"

	"gitee.com/gbatis/gbatis/v2"
)

// DM 方言（达梦，Oracle 语法族）。
type DM struct{}

// Name 返回方言名。
func (DM) Name() string { return "dm" }

// Quote 使用双引号。
func (DM) Quote(id string) string { return `"` + strings.ReplaceAll(id, `"`, `""`) + `"` }

// Placeholder 返回 ?。
func (DM) Placeholder(int) string { return "?" }

// LimitClause 渲染 LIMIT / OFFSET。
func (DM) LimitClause(limit, offset int) string {
	var b strings.Builder
	if limit > 0 {
		fmt.Fprintf(&b, "LIMIT %d", limit)
	}
	if offset > 0 {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "OFFSET %d", offset)
	}
	return b.String()
}

// AutoIncrementClause 渲染 IDENTITY。
func (DM) AutoIncrementClause() string { return "IDENTITY" }

// MaxParams 返回 32767。
func (DM) MaxParams() int { return 32767 }

// DefaultValuesInsert 生成达梦的无列插入语句。
func (DM) DefaultValuesInsert(table string) string {
	return fmt.Sprintf("INSERT INTO %s DEFAULT VALUES", quoteIdent(table))
}

// SupportsReturning 支持 RETURNING。
func (DM) SupportsReturning() bool { return true }

// ColumnType 推断达梦列类型。
func (DM) ColumnType(f *gbatis.FieldMeta) string { return oracleLike(f) }

// KingBase 方言（人大金仓，PostgreSQL 语法族）。
type KingBase struct{}

// Name 返回方言名。
func (KingBase) Name() string { return "kingbase" }

// Quote 使用双引号。
func (KingBase) Quote(id string) string { return `"` + strings.ReplaceAll(id, `"`, `""`) + `"` }

// Placeholder 返回 $n。
func (KingBase) Placeholder(n int) string { return fmt.Sprintf("$%d", n) }

// LimitClause 渲染 LIMIT / OFFSET。
func (KingBase) LimitClause(limit, offset int) string { return limitOffset(limit, offset) }

// AutoIncrementClause 渲染 SERIAL 语义。
func (KingBase) AutoIncrementClause() string { return "" }

// MaxParams 返回 65535。
func (KingBase) MaxParams() int { return 65535 }

// DefaultValuesInsert ���成人大金仓的无列插入语句。
func (KingBase) DefaultValuesInsert(table string) string {
	return fmt.Sprintf("INSERT INTO %s DEFAULT VALUES", quoteIdent(table))
}

// SupportsReturning 支持 RETURNING。
func (KingBase) SupportsReturning() bool { return true }

// ColumnType 推断人大金仓列类型。
func (KingBase) ColumnType(f *gbatis.FieldMeta) string { return postgresLike(f) }

// GaussDB 方言（openGauss / GaussDB，PostgreSQL 语法族）。
type GaussDB struct{}

// Name 返回方言名。
func (GaussDB) Name() string { return "gaussdb" }

// Quote 使用双引号。
func (GaussDB) Quote(id string) string { return `"` + strings.ReplaceAll(id, `"`, `""`) + `"` }

// Placeholder 返回 $n。
func (GaussDB) Placeholder(n int) string { return fmt.Sprintf("$%d", n) }

// LimitClause 渲染 LIMIT / OFFSET。
func (GaussDB) LimitClause(limit, offset int) string { return limitOffset(limit, offset) }

// AutoIncrementClause 渲染 SERIAL 语义。
func (GaussDB) AutoIncrementClause() string { return "" }

// MaxParams 返回 65535。
func (GaussDB) MaxParams() int { return 65535 }

// DefaultValuesInsert 生成 GaussDB 的无列插入语句。
func (GaussDB) DefaultValuesInsert(table string) string {
	return fmt.Sprintf("INSERT INTO %s DEFAULT VALUES", quoteIdent(table))
}

// SupportsReturning 支持 RETURNING。
func (GaussDB) SupportsReturning() bool { return true }

// ColumnType 推断 GaussDB 列类型。
func (GaussDB) ColumnType(f *gbatis.FieldMeta) string { return postgresLike(f) }

// MySQLCompat 是 MySQL 语法族方言的通用实现。
//
// 用于 OceanBase、TiDB、SequoiaDB、TQL、GBase 等兼容 MySQL 的数据库。
type MySQLCompat struct {
	// Name 方言名。
	DBName string
}

// Name 返回方言名。
func (m MySQLCompat) Name() string {
	if m.DBName == "" {
		return "mysqlcompat"
	}
	return m.DBName
}

// Quote 使用反引号。
func (m MySQLCompat) Quote(id string) string { return "`" + strings.ReplaceAll(id, "`", "``") + "`" }

// Placeholder 返回 ?。
func (m MySQLCompat) Placeholder(int) string { return "?" }

// LimitClause 渲染 LIMIT / OFFSET。
func (m MySQLCompat) LimitClause(limit, offset int) string {
	switch {
	case limit > 0 && offset > 0:
		return fmt.Sprintf("LIMIT %d OFFSET %d", limit, offset)
	case limit > 0:
		return fmt.Sprintf("LIMIT %d", limit)
	case offset > 0:
		return fmt.Sprintf("LIMIT 18446744073709551615 OFFSET %d", offset)
	}
	return ""
}

// AutoIncrementClause 渲染 AUTO_INCREMENT。
func (m MySQLCompat) AutoIncrementClause() string { return "AUTO_INCREMENT" }

// MaxParams 返回 900。
func (m MySQLCompat) MaxParams() int { return 900 }

// DefaultValuesInsert 生成 MySQL 兼容方言的无列插入语句。
func (m MySQLCompat) DefaultValuesInsert(table string) string {
	return fmt.Sprintf("INSERT INTO %s () VALUES ()", quoteIdent(table))
}

// SupportsReturning 不支持 RETURNING。
func (m MySQLCompat) SupportsReturning() bool { return false }

// ColumnType 推断 MySQL 兼容列类型。
func (m MySQLCompat) ColumnType(f *gbatis.FieldMeta) string { return mysqlLike(f) }

// 预置的 MySQL 兼容方言。
var (
	// OceanBase 方言。
	OceanBase = MySQLCompat{DBName: "oceanbase"}
	// TiDB 方言。
	TiDB = MySQLCompat{DBName: "tidb"}
	// SequoiaDB 方言。
	SequoiaDB = MySQLCompat{DBName: "sequoiadb"}
	// TQL 方言（天穹）。
	TQL = MySQLCompat{DBName: "tql"}
	// GBase 方言（南大通用，MySQL 模式）。
	GBase = MySQLCompat{DBName: "gbase"}
)

// limitOffset 渲染通用的 LIMIT / OFFSET。
func limitOffset(limit, offset int) string {
	var b strings.Builder
	if limit > 0 {
		fmt.Fprintf(&b, "LIMIT %d", limit)
	}
	if offset > 0 {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "OFFSET %d", offset)
	}
	return b.String()
}

// oracleLike 生成 Oracle 风格的列类型。
func oracleLike(f *gbatis.FieldMeta) string {
	switch f.GoType.Kind() {
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		return "NUMBER(19)"
	case 15, 16:
		return "BINARY_DOUBLE"
	case 17:
		return "NUMBER(1)"
	case 24:
		return "VARCHAR2(255)"
	case 23:
		return "BLOB"
	case 25:
		return "TIMESTAMP"
	default:
		return "VARCHAR2(255)"
	}
}

// postgresLike 生成 PostgreSQL 风格的列类型。
func postgresLike(f *gbatis.FieldMeta) string {
	switch f.GoType.Kind() {
	case 2, 3, 4, 5, 6, 7, 8:
		return "bigint"
	case 9, 10, 11, 12, 13, 14:
		return "numeric"
	case 15:
		return "real"
	case 16:
		return "double precision"
	case 17:
		return "boolean"
	case 24:
		return "varchar"
	case 23:
		return "bytea"
	case 25:
		return "timestamp"
	default:
		return "text"
	}
}

// mysqlLike 生成 MySQL 风格的列类型。
func mysqlLike(f *gbatis.FieldMeta) string {
	switch f.GoType.Kind() {
	case 2, 3, 4, 5, 6, 7, 8:
		return "bigint"
	case 9, 10, 11, 12, 13, 14:
		return "bigint unsigned"
	case 15:
		return "float"
	case 16:
		return "double"
	case 17:
		return "tinyint(1)"
	case 24:
		return "varchar(255)"
	case 23:
		return "blob"
	case 25:
		return "datetime"
	default:
		return "text"
	}
}

// OpenDM 打开达梦连接。
func OpenDM(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(DM{})}, opts...)
	return gbatis.Open("dm", dsn, all...)
}

// OpenKingBase 打开人大金仓连接。
func OpenKingBase(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(KingBase{})}, opts...)
	return gbatis.Open("kingbase", dsn, all...)
}

// OpenGaussDB 打开 openGauss 连接。
func OpenGaussDB(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(GaussDB{})}, opts...)
	return gbatis.Open("opengauss", dsn, all...)
}

// OpenOceanBase 打开 OceanBase（MySQL 模式）连接。
func OpenOceanBase(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(OceanBase)}, opts...)
	return gbatis.Open("oceanbase", dsn, all...)
}

// OpenTiDB 打开 TiDB 连接。
func OpenTiDB(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(TiDB)}, opts...)
	return gbatis.Open("tidb", dsn, all...)
}

// quoteIdent 给标识符加反引号。
func quoteIdent(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}
