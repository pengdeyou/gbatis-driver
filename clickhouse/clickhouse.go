// Package clickhouse 提供 ClickHouse 的 gbatis 方言支持。
//
// ClickHouse 是面向 OLAP 的列式数据库，与 MySQL 语法相近但差异明显：
//   - 标识符引号用双引号或反引号（反引号兼容性更好）
//   - 没有传统主键外键约束，自增用 ReplacingMergeTree 引擎
//   - 分区键、排序键、TTL 是建表的关键部分
//   - 批量写入建议用批量 INSERT 而非单条
package clickhouse

import (
	"fmt"
	"strings"

	"gitee.com/gbatis/gbatis/v2"
)

// Dialect 是 ClickHouse 方言。
type Dialect struct {
	// Database 默认数据库名（用于建表时省略库名前缀）。
	Database string
}

// Name 返回方言名。
func (d Dialect) Name() string { return "clickhouse" }

// Quote 使用反引号（ClickHouse 兼容 MySQL 风格）。
func (d Dialect) Quote(id string) string { return "`" + strings.ReplaceAll(id, "`", "``") + "`" }

// Placeholder 返回 ?（ClickHouse 驱动支持占位符）。
func (d Dialect) Placeholder(int) string { return "?" }

// LimitClause 渲染 LIMIT / OFFSET（ClickHouse 语法为 LIMIT n OFFSET m）。
func (d Dialect) LimitClause(limit, offset int) string {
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

// AutoIncrementClause 返回空（ClickHouse 无自增列）。
func (d Dialect) AutoIncrementClause() string { return "" }

// MaxParams 返回单语句参数上限（ClickHouse 建议不超过 65535）。
func (d Dialect) MaxParams() int { return 65535 }

// DefaultValuesInsert 生成 ClickHouse 的无列插入语句。
func (d Dialect) DefaultValuesInsert(table string) string {
	return fmt.Sprintf("INSERT INTO %s DEFAULT VALUES", d.Quote(table))
}

// SupportsReturning 不支持 RETURNING。
func (d Dialect) SupportsReturning() bool { return false }

// ColumnType 推断 ClickHouse 列类型。
func (d Dialect) ColumnType(f *gbatis.FieldMeta) string {
	switch f.GoType.Kind() {
	case 2, 3, 4, 5, 6, 7, 8: // Int..Int64
		return "Int64"
	case 9, 10, 11, 12, 13, 14: // Uint..Uint64
		return "UInt64"
	case 15, 16: // Float32/64
		return "Float64"
	case 17: // Bool
		return "UInt8"
	case 24: // String
		return "String"
	case 23: // Slice
		return "String"
	case 25: // Struct
		return "DateTime64(3)"
	default:
		return "String"
	}
}

// TableOptions 是 ClickHouse 建表引擎选项。
type TableOptions struct {
	// Engine 合并引擎，默认 ReplacingMergeTree。
	Engine string
	// OrderBy 排序键，默认按主键。
	OrderBy string
	// PartitionBy 分区键表达式。
	PartitionBy string
	// TTL 过期策略表达式。
	TTL string
	// Settings 额外设置。
	Settings []string
}

// BuildCreateTable 生成 ClickHouse 建表语句。
//
//	type Event struct {
//	    ID   uint64 `gbatis:"column:id;primaryKey"`
//	    Name string `gbatis:"column:name"`
//	}
//	sql := clickhouse.BuildCreateTable(&Event{}, clickhouse.TableOptions{
//	    Engine: "ReplacingMergeTree",
//	    OrderBy: "id",
//	    PartitionBy: "toYYYYMM(created_at)",
//	})
func BuildCreateTable(entity any, opts TableOptions) (string, error) {
	meta, err := gbatis.MetaOf(entity)
	if err != nil {
		return "", err
	}
	d := Dialect{}

	engine := opts.Engine
	if engine == "" {
		engine = "ReplacingMergeTree"
	}
	orderBy := opts.OrderBy
	if orderBy == "" {
		if len(meta.PrimaryKeys) > 0 {
			cols := make([]string, len(meta.PrimaryKeys))
			for i, f := range meta.PrimaryKeys {
				cols[i] = d.Quote(f.Column)
			}
			orderBy = "(" + strings.Join(cols, ", ") + ")"
		} else {
			orderBy = "tuple()"
		}
	}

	var b strings.Builder
	b.WriteString("CREATE TABLE IF NOT EXISTS ")
	b.WriteString(d.Quote(meta.Table))
	b.WriteString(" (")

	defs := make([]string, 0, len(meta.Fields))
	for _, f := range meta.Fields {
		def := d.Quote(f.Column) + " " + d.ColumnType(f)
		if f.HasDefault && f.Default != "" {
			def += " DEFAULT " + f.Default
		}
		defs = append(defs, def)
	}
	b.WriteString(strings.Join(defs, ", "))
	b.WriteString(") ENGINE = " + engine)
	if opts.PartitionBy != "" {
		b.WriteString(" PARTITION BY " + opts.PartitionBy)
	}
	b.WriteString(" ORDER BY " + orderBy)
	if opts.TTL != "" {
		b.WriteString(" TTL " + opts.TTL)
	}
	if len(opts.Settings) > 0 {
		b.WriteString(" SETTINGS " + strings.Join(opts.Settings, ", "))
	}
	return b.String(), nil
}

// Open 打开 ClickHouse 连接并绑定 gbatis 方言。
func Open(dsn string, opts ...gbatis.Option) (*gbatis.Engine, error) {
	all := append([]gbatis.Option{gbatis.WithDialect(Dialect{})}, opts...)
	return gbatis.Open("clickhouse", dsn, all...)
}
