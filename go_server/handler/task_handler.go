package handler

import (
	"brain/config_loader"
	"brain/database"
	"brain/model"
	"brain/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// =======================
// 1️⃣ 提交分析任务（异步）
// =======================
func AnalyzeImage() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 【关键修改】从 AuthMiddleware 中间件获取解析出的 UserID
		// 这里的 "userID" 必须与中间件 c.Set("userID", ...) 保持一致
		uidVal, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "获取用户信息失败，请重新登录"})
			return
		}

		// 1. 获取上传文件
		file, err := c.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "文件上传失败"})
			return
		}

		// 2. 生成唯一任务ID
		taskID := uuid.New().String()
		dst := config_loader.AppConfig.Upload.Dir + taskID + "_" + file.Filename

		// 3. 保存文件
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "文件保存失败"})
			return
		}

		// 4. 创建任务（初始状态：处理中）
		// 【关键修改】在结构体中填充 UserID
		task := model.PredictionTask{
			TaskID:       taskID,
			UserID:       parseUint(uidVal.(string)), // 绑定所属用户
			OriginalName: file.Filename,
			FilePath:     dst,
			Status:       model.StatusProcessing,
		}

		if err := database.DB.Create(&task).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "任务记录创建失败"})
			return
		}

		// 5. 丢进 Worker Pool 队列（异步执行内容保持不变）
		service.JobQueue <- service.Job{
			Task: task,
			Api:  config_loader.AppConfig.Python.API,
		}

		// 6. 立即返回 taskID
		c.JSON(http.StatusOK, gin.H{
			"task_id": taskID,
			"status":  "processing",
		})
	}
}

// =======================
// 2️⃣ 查询单个任务状态
// =======================
func GetTask(c *gin.Context) {
	taskID := c.Param("id")
	// 【关键修改】为了安全，查询时加上 user_id 限制，防止 A 用户查到 B 用户的结果
	uidVal, _ := c.Get("userID")

	var task model.PredictionTask
	// 增加 .Where("user_id = ?", ...) 约束
	if err := database.DB.Where("task_id = ? AND user_id = ?", taskID, uidVal).First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在或无权访问"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id":       task.TaskID,
		"original_name": task.OriginalName,
		"status":        task.Status,
		"tumor_ratio":   task.TumorRatio,
		"duration":      task.Duration,
		"mask_data":     task.MaskData,
		"error_msg":     task.ErrorMsg,
	})
}

// =======================
// 3️⃣ 历史任务分页查询
// =======================
func ListTasks(c *gin.Context) {
	// 【关键修改】获取当前用户 ID，确保只返回自己的历史记录
	uidVal, _ := c.Get("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	var tasks []model.PredictionTask
	var total int64

	// 【关键修改】所有查询都加上 .Where("user_id = ?", uidVal)
	query := database.DB.Model(&model.PredictionTask{}).Where("user_id = ?", uidVal)

	query.Count(&total)

	query.Order("id desc").
		Limit(size).
		Offset((page - 1) * size).
		Find(&tasks)

	c.JSON(http.StatusOK, model.PageResult{
		Total: total,
		Rows:  tasks,
	})
}

// 辅助工具函数：将 string 转为 uint
func parseUint(s string) uint {
	u, _ := strconv.ParseUint(s, 10, 32)
	return uint(u)
}
