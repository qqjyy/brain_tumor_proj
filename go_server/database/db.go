package database

import (
	"brain/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB 初始化 SQLite 数据库
func InitDB(dbName string) {
	// 1. 连接数据库 (使用 glebarez/sqlite 不需要 CGO，跨平台兼容性更好)
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 2. 自动同步表结构 [关键修改]
	// 这里必须按顺序放入模型，GORM 会自动根据 model 定义创建或更新数据库表
	// 现在会同时创建 'users' 表和 'prediction_tasks' 表
	err = db.AutoMigrate(
		&model.User{},           // 新增：用户表
		&model.PredictionTask{}, // 原有：任务表
	)

	if err != nil {
		panic("数据库表结构同步失败: " + err.Error())
	}

	// 3. 将连接实例赋值给全局变量供全局调用
	DB = db
}
