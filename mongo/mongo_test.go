package mongo

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/gbatis/gbatis/v2"
)

// User 是测试实体。
type User struct {
	ID   string `bson:"_id"`
	Name string `bson:"name"`
	Age  int    `bson:"age"`
}

func TestToSnake(t *testing.T) {
	cases := map[string]string{
		"UserName":  "user_name",
		"ID":        "id",
		"Name":      "name",
		"createdAt": "created_at",
	}
	for in, want := range cases {
		if got := toSnake(in); got != want {
			t.Errorf("toSnake(%s) = %s, 期望 %s", in, got, want)
		}
	}
}

func TestHasUpdateOperator(t *testing.T) {
	if !hasUpdateOperator(bson.M{"$set": bson.M{"a": 1}}) {
		t.Error("应识别 $set 操作符")
	}
	if hasUpdateOperator(bson.M{"a": 1}) {
		t.Error("普通文档不应识别为操作符")
	}
}

func TestToSetUpdate_Struct(t *testing.T) {
	u := User{ID: "u1", Name: "张三", Age: 30}
	m, err := toSetUpdate(u)
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	set, ok := m["$set"].(bson.M)
	if !ok {
		t.Fatalf("应转换为 $set: %v", m)
	}
	if set["name"] != "张三" {
		t.Errorf("字段转换错误: %v", set)
	}
	if set["age"] != 30 {
		t.Errorf("字段转换错误: %v", set)
	}
}

func TestToSetUpdate_Map(t *testing.T) {
	m, err := toSetUpdate(bson.M{"name": "李四"})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	set, ok := m["$set"].(bson.M)
	if !ok {
		t.Fatalf("应转换为 $set: %v", m)
	}
	if set["name"] != "李四" {
		t.Errorf("字段转换错误: %v", set)
	}
}

func TestToSetUpdate_OperatorPreserved(t *testing.T) {
	// 已含操作符的文档应原样保留
	src := bson.M{"$inc": bson.M{"age": 1}}
	m, err := toSetUpdate(src)
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if _, ok := m["$inc"]; !ok {
		t.Errorf("操作符文档应原样保留: %v", m)
	}
}

func TestToSetUpdate_Nil(t *testing.T) {
	if _, err := toSetUpdate(nil); err == nil {
		t.Error("nil 更新应报错")
	}
}

// TestRepository_Integration 需要真实 MongoDB，通过 MONGO_URI 环境变量启用。
//
//	MONGO_URI="mongodb://127.0.0.1:27017" go test ./mongo -run Integration
func TestRepository_Integration(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("未设置 MONGO_URI，跳过 MongoDB 集成测试")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatalf("连接 MongoDB 失败: %v", err)
	}
	defer client.Disconnect(ctx)

	db := client.Database("gbatis_test")
	repo := NewRepository[User](db, "users")
	_ = db.Collection("users").Drop(ctx)

	u := &User{ID: "u1", Name: "张三", Age: 30}
	if err := repo.Insert(ctx, u); err != nil {
		t.Fatalf("插入失败: %v", err)
	}

	got, err := repo.FindByID(ctx, "u1")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if got.Name != "张三" {
		t.Errorf("查询结果错误: %+v", got)
	}

	n, err := repo.Update(ctx, bson.M{"_id": "u1"}, bson.M{"$set": bson.M{"age": 31}})
	if err != nil {
		t.Fatalf("更新失败: %v", err)
	}
	if n != 1 {
		t.Errorf("更新条数错误: %d", n)
	}

	list, err := repo.Find(ctx, bson.M{"age": bson.M{"$gte": 18}}, gbatis.WithLimit(10))
	if err != nil {
		t.Fatalf("条件查询失败: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("条件查询结果错误: %d", len(list))
	}

	cnt, err := repo.Count(ctx, bson.M{})
	if err != nil {
		t.Fatalf("统计失败: %v", err)
	}
	if cnt != 1 {
		t.Errorf("统计错误: %d", cnt)
	}

	del, err := repo.Delete(ctx, bson.M{"_id": "u1"})
	if err != nil {
		t.Fatalf("删除失败: %v", err)
	}
	if del != 1 {
		t.Errorf("删除条数错误: %d", del)
	}

	// 未命中应返回 ErrNoRows
	if _, err := repo.FindByID(ctx, "not-exist"); err != gbatis.ErrNoRows {
		t.Errorf("未命中应返回 ErrNoRows，实际 %v", err)
	}
}
