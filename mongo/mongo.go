// Package mongo 提供 MongoDB 的 gbatis 仓储实现。
//
// 与关系型不同，MongoDB 是文档数据库：过滤条件、更新操作都用 BSON 文档表达。
// 本包实现 gbatis.Repository[T] 契约，让上层代码在关系型与文档型之间自由切换。
//
//	type User struct {
//	    gbatis.BaseModel
//	    Name string `bson:"name" json:"name"`
//	}
//
//	repo := mongo.NewRepository[User](db, "users")
//	err := repo.Insert(ctx, &User{Name: "张三"})
package mongo

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/gbatis/gbatis/v2"
)

// Repository 是 MongoDB 仓储实现。
type Repository[T any] struct {
	coll       *mongo.Collection
	meta       *gbatis.ModelMeta
	collection string
}

// NewRepository 创建 MongoDB 仓储。
func NewRepository[T any](db *mongo.Database, collection string) *Repository[T] {
	var zero T
	meta, _ := gbatis.MetaOf(zero)
	return &Repository[T]{
		coll:       db.Collection(collection),
		meta:       meta,
		collection: collection,
	}
}

// NewRepositoryFromCollection 用已有 Collection 创建仓储。
func NewRepositoryFromCollection[T any](coll *mongo.Collection) *Repository[T] {
	var zero T
	meta, _ := gbatis.MetaOf(zero)
	return &Repository[T]{coll: coll, meta: meta, collection: coll.Name()}
}

// Collection 返回底层 Collection。
func (r *Repository[T]) Collection() *mongo.Collection { return r.coll }

// Insert 插入一个文档。
func (r *Repository[T]) Insert(ctx context.Context, doc *T) error {
	if doc == nil {
		return errors.New("mongo: 插入的文档不能为 nil")
	}
	if _, err := r.coll.InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("mongo: 插入失败: %w", err)
	}
	return nil
}

// InsertMany 批量插入文档。
func (r *Repository[T]) InsertMany(ctx context.Context, docs []T) error {
	if len(docs) == 0 {
		return nil
	}
	list := make([]any, len(docs))
	for i := range docs {
		list[i] = docs[i]
	}
	if _, err := r.coll.InsertMany(ctx, list); err != nil {
		return fmt.Errorf("mongo: 批量插入失败: %w", err)
	}
	return nil
}

// FindByID 按主键查询单个文档。
func (r *Repository[T]) FindByID(ctx context.Context, id any) (*T, error) {
	filter := bson.M{"_id": id}
	var out T
	err := r.coll.FindOne(ctx, filter).Decode(&out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, gbatis.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("mongo: 查询失败: %w", err)
	}
	return &out, nil
}

// Find 按过滤条件查询文档列表。
func (r *Repository[T]) Find(ctx context.Context, filter any, opts ...gbatis.FindOption) ([]T, error) {
	o := gbatis.NewFindOptions(opts...)
	findOpts := options.Find()
	if o.Limit > 0 {
		findOpts.SetLimit(o.Limit)
	}
	if o.Skip > 0 {
		findOpts.SetSkip(o.Skip)
	}
	if len(o.Sort) > 0 {
		sortDoc := bson.D{}
		for field, dir := range o.Sort {
			sortDoc = append(sortDoc, bson.E{Key: field, Value: dir})
		}
		findOpts.SetSort(sortDoc)
	}

	cur, err := r.coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, fmt.Errorf("mongo: 查询失败: %w", err)
	}
	defer cur.Close(ctx)

	var out []T
	if err := cur.All(ctx, &out); err != nil {
		return nil, fmt.Errorf("mongo: 读取结果失败: %w", err)
	}
	return out, nil
}

// FindOne 按过滤条件查询单个文档。
func (r *Repository[T]) FindOne(ctx context.Context, filter any, opts ...gbatis.FindOption) (*T, error) {
	list, err := r.Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, gbatis.ErrNoRows
	}
	return &list[0], nil
}

// Count 统计符合条件的文档数。
func (r *Repository[T]) Count(ctx context.Context, filter any) (int64, error) {
	n, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("mongo: 统计失败: %w", err)
	}
	return n, nil
}

// Update 按过滤条件更新（$set 语义），返回受影响文档数。
func (r *Repository[T]) Update(ctx context.Context, filter any, update any) (int64, error) {
	set, err := toSetUpdate(update)
	if err != nil {
		return 0, err
	}
	res, err := r.coll.UpdateMany(ctx, filter, set)
	if err != nil {
		return 0, fmt.Errorf("mongo: 更新失败: %w", err)
	}
	return res.ModifiedCount, nil
}

// Delete 按过滤条件删除，返回删除的文档数。
func (r *Repository[T]) Delete(ctx context.Context, filter any) (int64, error) {
	res, err := r.coll.DeleteMany(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("mongo: 删除失败: %w", err)
	}
	return res.DeletedCount, nil
}

// toSetUpdate 把更新参数转换为 $set 文档。
//
// 支持两种形式：
//   - 结构体 / map：字段全量覆盖
//   - 已含 $set 等操作符的文档：原样使用
func toSetUpdate(update any) (bson.M, error) {
	if update == nil {
		return nil, errors.New("mongo: 更新内容不能为 nil")
	}
	if m, ok := update.(bson.M); ok {
		if hasUpdateOperator(m) {
			return m, nil
		}
		return bson.M{"$set": m}, nil
	}
	if m, ok := update.(bson.D); ok {
		doc := bson.M{}
		for _, e := range m {
			doc[e.Key] = e.Value
		}
		if hasUpdateOperator(doc) {
			return doc, nil
		}
		return bson.M{"$set": doc}, nil
	}

	// 结构体：按 bson 标签拆分字段
	rv := reflect.ValueOf(update)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil, errors.New("mongo: 更新内容不能为 nil")
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("mongo: 不支持的更新类型 %T", update)
	}
	doc := bson.M{}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		if sf.PkgPath != "" {
			continue
		}
		tag := sf.Tag.Get("bson")
		if tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		if name == "" {
			name = toSnake(sf.Name)
		}
		doc[name] = rv.Field(i).Interface()
	}
	return bson.M{"$set": doc}, nil
}

// hasUpdateOperator 判断文档是否已包含更新操作符。
func hasUpdateOperator(m bson.M) bool {
	for k := range m {
		if len(k) > 0 && k[0] == '$' {
			return true
		}
	}
	return false
}

// toSnake 把驼峰转下划线。
func toSnake(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			if i > 0 && (s[i-1] < 'A' || s[i-1] > 'Z') {
				b = append(b, '_')
			}
			b = append(b, c+32)
			continue
		}
		b = append(b, c)
	}
	return string(b)
}

// 确保实现 gbatis.Repository 契约
var _ gbatis.Repository[struct{}] = (*Repository[struct{}])(nil)

// Timeout 返回默认的上下文超时时长。
const Timeout = 10 * time.Second
