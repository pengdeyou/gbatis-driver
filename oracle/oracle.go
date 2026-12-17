// Package oracle 提供 Oracle 数据库的 gbatis 方言支持。
package oracle

import (
	"fmt"
	"strings"

	"gitee.com/gbatis/gbatis/v2"
)

// Dialect 是 Oracle 方言。
type Dialect struct{}

// Name 返回方言名。
func (d Dialect) Name() string { return "oracle" }

// Quote 使用双引号。
func (d Dialect) Quote(id string) string { return `"` + strings.ReplaceAll(id, `"`, `""`) + `"` }

// Placeholder 返回 :1 风格。
func (d Dialect) Placeholder(n int) string { return fmt.Sprintf(":%d", n) }

// LimitClause 渲染 OFFSET / FETCH（Oracle 12c+）。
func (d Dialect) LimitClause(limit, offset int) string {
	switch {
	case limit > 0 && offset > 0:
		return fmt.Sprintf("OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", offset, limit)
	case limit > 0:
		return fmt.Sprintf("FETCH NEXT %d ROWS ONLY", limit)
	case offset > 0:
		return fmt.Sprintf("OFFSET %d ROWS", offset)
	}
	return ""
}

// AutoIncrementClause 返回空（Oracle 用 SEQUENCE + TRIGGER）。
func (d Dialect) AutoIncrementClause() string { return "" }

// MaxParams 返回 65535。
func (d Dialect) MaxParams() int { return 65535 }

// DefaultValuesInsert 生成 Oracle 的无列插入语句。
func (d Dialect) DefaultValuesInsert(table string) string {
	return fmt.Sprintf("INSERT INTO %s DEFAULT VALUES", `"`+strings.ReplaceAll(table, `"`, `""`)+`"`)
}

// SupportsReturning 支持 RETURNING INTO。
func (d Dialect) SupportsReturning() bool { return true }

// ColumnType 推断 Oracle 列类型。
func (d Dialect) ColumnType(f *gbatis.FieldMeta) string {
	switch f.GoType.Kind() {
	case 2, 3, 4, 5, 6, 7, 8:
		return "NUMBER(19)"
	case 9, 10, 11, 12, 13, 14:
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

// Open 打开 Oracle 连接并绑定 gbatis 方言。
func Open(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(Dialect{})}, opts...)
	return gbatis.Open("oracle", dsn, all...)
}
