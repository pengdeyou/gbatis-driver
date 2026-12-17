# gbatis-driver

GoBatis 的**数据库驱动与方言集合**，配套核心库 [`gitee.com/gbatis/gbatis/v2`](https://gitee.com/gbatis/gbatis/tree/v2)。

> 依赖方向：**driver → core**，单向无循环。
> 核心库不依赖 driver，可独立使用。

## 📦 支持的数据库

| 数据库 | 方言包 | 驱动名 | 说明 |
| --- | --- | --- | --- |
| MySQL / 5.7 / 8.x | 核心库 `gbatis.MySQLDialect` | `mysql` | |
| PostgreSQL | 核心库 `gbatis.PostgresDialect` | `postgres` | |
| SQLite | 核心库 `gbatis.SQLiteDialect` | `sqlite` | |
| **ClickHouse** | `clickhouse` | `clickhouse` | OLAP，含 `BuildCreateTable`（引擎/分区/排序键/TTL） |
| **SQL Server** | `sqlserver` | `sqlserver` | 方括号标识符、`@p1` 占位符、`OFFSET/FETCH` 分页 |
| Oracle | `oracle` | `oracle` | `:1` 占位符、12c+ `OFFSET/FETCH` |
| 达梦 DM | `domestic.DM` | `dm` | Oracle 语法族 |
| 人大金仓 KingBase | `domestic.KingBase` | `postgres` | PostgreSQL 语法族 |
| openGauss / GaussDB | `domestic.GaussDB` | `postgres` | PostgreSQL 语法族 |
| OceanBase | `domestic.OceanBase` | `mysql` | MySQL 语法族 |
| TiDB | `domestic.TiDB` | `mysql` | MySQL 语法族 |
| SequoiaDB | `domestic.SequoiaDB` | `mysql` | 巨杉，MySQL 语法族 |
| 天穹 TQL | `domestic.TQL` | `mysql` | MySQL 语法族 |
| 南大通用 GBase | `domestic.GBase` | `mysql` | MySQL 模式 |
| **MongoDB** | `mongo` | `mongo` | 文档型，实现 `gbatis.Repository[T]` 契约 |

## 🚀 快速开始

### 统一入口

```go
import (
    "gitee.com/gbatis/gbatis/v2"
    "gitee.com/gbatis/gbatis-driver/v2"
)

engine, err := driver.Open("clickhouse", dsn)
if err != nil {
    log.Fatal(err)
}
defer engine.Close()

// 方言自动绑定
users, err := gbatis.NewQuery[User]().
    Where(gbatis.Eq("status", 1)).
    Find(ctx, engine)
```

### ClickHouse 建表

ClickHouse 没有传统的主键外键约束，建表依赖**引擎 + 分区键 + 排序键**：

```go
import "gitee.com/gbatis/gbatis-driver/v2/clickhouse"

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
// CREATE TABLE IF NOT EXISTS `events` (`id` UInt64, `name` String, `created_at` Int64)
// ENGINE = ReplacingMergeTree PARTITION BY toYYYYMM(created_at) ORDER BY id TTL ...
```

### MongoDB

MongoDB 是文档数据库，过滤与更新用 BSON 文档表达。本包实现核心库的 `Repository[T]` 契约，
上层业务代码在关系型与文档型之间切换时无需改结构：

```go
import (
    "go.mongodb.org/mongo-driver/mongo"
    "gitee.com/gbatis/gbatis-driver/v2/mongo"
)

type User struct {
    ID   string `bson:"_id"`
    Name string `bson:"name"`
    Age  int    `bson:"age"`
}

repo := mongo.NewRepository[User](db, "users")

err := repo.Insert(ctx, &User{ID: "u1", Name: "张三", Age: 30})

users, err := repo.Find(ctx, bson.M{"age": bson.M{"$gte": 18}},
    gbatis.WithLimit(10),
    gbatis.WithSort("age", false))

n, err := repo.Update(ctx, bson.M{"_id": "u1"}, bson.M{"$set": bson.M{"age": 31}})
```

`Update` 支持两种形式：结构体（自动转 `$set`）或已含 `$set`/`$inc` 等操作符的 BSON 文档。

## 🧪 测试

```bash
go test ./...
```

## 📄 License

MIT
