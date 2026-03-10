package model

import (
	"gorm.io/gorm"
)

// 任务状态常量定义
const (
	StatusProcessing = 1 // 正在处理
	StatusSuccess    = 2 // 处理成功
	StatusFailed     = 3 // 处理失败
)

// User 用户模型 [新增]
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;notNull" json:"username"` // 用户名唯一
	Password string `gorm:"notNull" json:"-"`                    // 存储哈希后的密码，JSON序列化时隐藏
}

// PredictionTask 预测任务模型 [修改]
// 增加了 UserID 字段以支持多用户系统，每个用户的诊断记录相互隔离
type PredictionTask struct {
	gorm.Model
	TaskID       string  `gorm:"uniqueIndex;type:varchar(100)" json:"task_id"` // 任务唯一标识(UUID)
	UserID       uint    `gorm:"index" json:"user_id"`                         // 所属用户的ID [核心新增]
	OriginalName string  `json:"original_name"`                                // 上传时的原始文件名
	FilePath     string  `json:"file_path"`                                    // 服务器存储路径
	MaskData     string  `gorm:"type:longtext" json:"mask_data"`               // AI返回的Base64结果图
	Status       int     `json:"status"`                                       // 任务状态 (1,2,3)
	Duration     float64 `json:"duration"`                                     // AI推理耗时
	TumorRatio   string  `json:"tumor_ratio"`                                  // 肿瘤占比分析结果
	ErrorMsg     string  `json:"error_msg"`                                    // 失败时的错误描述
}

// PageResult 分页查询通用结构
type PageResult struct {
	Total int64       `json:"total"` // 总条数
	Rows  interface{} `json:"rows"`  // 数据列表 (PredictionTask 数组)
}
