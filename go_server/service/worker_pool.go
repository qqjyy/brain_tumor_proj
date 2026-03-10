package service

import (
	"brain/database"
	"brain/model"
	"encoding/json"
	"fmt" // 必须引入 fmt 用于调试日志
	"time"
)

type Job struct {
	Task model.PredictionTask
	Api  string
}

var JobQueue chan Job

func InitWorkerPool(workerCount int, queueSize int) {
	JobQueue = make(chan Job, queueSize)
	fmt.Printf("[Worker] 正在启动 %d 个工作协程...\n", workerCount)
	for i := 0; i < workerCount; i++ {
		go worker(i) // 传入 ID 方便观察日志
	}
}

func worker(id int) {
	fmt.Printf("[Worker %d] 已就绪\n", id)
	for job := range JobQueue {
		fmt.Printf("[Worker %d] 开始处理任务: %s\n", id, job.Task.TaskID)
		process(job)
		fmt.Printf("[Worker %d] 任务处理结束\n", id)
	}
}

func process(job Job) {
	start := time.Now()
	respByte, err := CallPythonAI(job.Api, job.Task.FilePath)
	duration := time.Since(start).Seconds()

	if err != nil {
		fmt.Printf("[Error] 调用 Python AI 失败: %v\n", err)
		database.DB.Model(&job.Task).Updates(map[string]interface{}{
			"status":    model.StatusFailed,
			"error_msg": err.Error(),
		})
		return
	}

	var aiRes map[string]interface{}
	if err := json.Unmarshal(respByte, &aiRes); err != nil {
		fmt.Printf("[Error] 解析 JSON 失败: %v\n", err)
		return
	}

	// ✅ 提取分析数据
	analysis, _ := aiRes["analysis"].(map[string]interface{})

	// ✅ 提取 Mask 字符串
	maskStr, ok := aiRes["mask"].(string)
	if !ok || len(maskStr) == 0 {
		fmt.Println("[Warning] Python 返回的 mask 字段为空！")
	} else {
		fmt.Printf("[Success] 成功获取 Mask 数据，长度: %d\n", len(maskStr))
	}

	// ✅ 处理占比字符串
	ratioStr := ""
	if analysis != nil {
		if r, ok := analysis["tumor_ratio"].(string); ok {
			ratioStr = r
		} else {
			ratioStr = fmt.Sprintf("%v", analysis["tumor_ratio"])
		}
	}

	// ✅ 使用 Map 更新数据库 (GORM 更新大数据字段最推荐的方式)
	err = database.DB.Model(&job.Task).Updates(map[string]interface{}{
		"status":      model.StatusSuccess,
		"mask_data":   maskStr, // 确保这里的 key 和数据库字段名一致
		"duration":    duration,
		"tumor_ratio": ratioStr,
	}).Error

	if err != nil {
		fmt.Printf("[Error] 数据库更新失败: %v\n", err)
	}
}
