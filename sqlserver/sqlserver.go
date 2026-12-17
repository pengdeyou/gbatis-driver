// Package sqlserver 提供 Microsoft SQL Server 的 gbatis 方言支持。
package sqlserver

import (
	"fmt"
	"strings"

	"gitee.com/gbatis/gbatis/v2"
)

// Dialect 是 SQL Server 方言。
type Dialect struct{}

// Name 返回方言名。
func (d Dialect) Name() string { return "sqlserver" }

// Quote 使用方括号。
func (d Dialect) Quote(id string) string {
	return "[" + strings.ReplaceAll(id, "]", "]]") + "]"
}

// Placeholder 返回 @p1 风格（sqlserver 驱动使用命名参数）。
func (d Dialect) Placeholder(n int) string { return fmt.Sprintf("@p%d", n) }

// LimitClause 渲染 OFFSET / FETCH（SQL Server 2012+ 必须带 ORDER BY）。
func (d Dialect) LimitClause(limit, offset int) string {
	switch {
	case limit > 0 && offset > 0:
		return fmt.Sprintf("OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", offset, limit)
	case limit > 0:
		return fmt.Sprintf("OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", limit)
	case offset > 0:
		return fmt.Sprintf("OFFSET %d ROWS", offset)
	}
	return ""
}

// AutoIncrementClause 渲染 IDENTITY。
func (d Dialect) AutoIncrementClause() string { return "IDENTITY" }

// MaxParams 返回 2100（SQL Server 参数上限）。
func (d Dialect) MaxParams() int { return 2100 }

// DefaultValuesInsert 生成 SQL Server 的无列插入语句。
func (d Dialect) DefaultValuesInsert(table string) string {
	return fmt.Sprintf("INSERT INTO %s DEFAULT VALUES", "["+strings.ReplaceAll(table, "]", "]]")+"]")
}

// SupportsReturning 不支持 RETURNING。
func (d Dialect) SupportsReturning() bool { return false }

// ColumnType 推断 SQL Server 列类型。
func (d Dialect) ColumnType(f *gbatis.FieldMeta) string {
	switch f.GoType.Kind() {
	case 2, 3, 4, 5, 6, 7, 8: // Int..Int64
		return "BIGINT"
	case 9, 10, 11, 12, 13, 14: // Uint..Uint64
		return "BIGINT"
	case 15, 16:
		return "FLOAT"
	case 17:
		return "BIT"
	case 24:
		return "NVARCHAR(255)"
	case 23:
		return "VARBINARY(MAX)"
	case 25:
		return "DATETIME2"
	default:
		return "NVARCHAR(255)"
	}
}

// Open 打开 SQL Server 连接并绑定 gbatis 方言。
func Open(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(Dialect{})}, opts...)
	return gbatis.Open("sqlserver", dsn, all...)
}
