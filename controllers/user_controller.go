package controllers

import (
	"log"
	"my-go-api/common"
	"my-go-api/models"
	"my-go-api/services"
	"my-go-api/tasks"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// 实例化 Service (类似于 Laravel 的依赖注入，这里先简单用全局或局部变量)
var userService = services.UserService{}

type UpdateUserRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=20"`
	Email string `json:"email" binding:"omitempty,email"`
}

func Register(c *gin.Context) {
	// 1. 定义一个结构体来接收前端传来的 JSON 参数
	// 这有点像 Laravel 的 FormRequest 或 $request->validate()
	var requestBody struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	// 2. 解析 JSON 并绑定到结构体 (ShouldBindJSON)
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数错误" + err.Error(),
		})
		return
	}

	user, err := userService.Register(requestBody.Name, requestBody.Email, requestBody.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 5. 返回结果
	c.JSON(http.StatusOK, gin.H{
		"message": "注册成功",
		"user_id": user.ID,
	})
}

func Login(c *gin.Context) {
	var requestBody struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindBodyWithJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数不完整",
		})
		return
	}

	token, user, err := userService.Login(requestBody.Email, requestBody.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	key := "login_count:" + strconv.FormatUint(uint64(user.ID), 10)
	count, _ := common.Rdb.Incr(common.Ctx, key).Result()

	// 3. 异步邮件通知
	task, err := tasks.NewEmailDeliveryTask(user.ID, "bomb")
	if err != nil {
		log.Println("任务创建失败")
	}
	info, err := common.QueueClient.Enqueue(task, asynq.MaxRetry(3))
	if err != nil {
		log.Println("任务投递失败：", err)
	} else {
		common.Log.Info("📦 任务已入队", zap.String("id", info.ID), zap.String("queue", info.Queue))
	}

	c.JSON(http.StatusOK, gin.H{"a": 12})

	// 4. 返回token
	c.JSON(http.StatusOK, gin.H{
		"message":     "登录成功",
		"token":       token,
		"login_count": count,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func Info(c *gin.Context) {
	// 从上下文中取出中间件存进去的 userId
	userId, _ := c.Get("userId")

	// 查询
	var user models.User
	common.DB.First(&user, userId)

	c.JSON(http.StatusOK, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}

// GetUsers 获取用户列表 (带分页)
func GetUsers(c *gin.Context) {
	// 1. 获取分页参数 (默认为第 1 页，每页 10 条)
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	users, total, err := userService.GetUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询失败",
		})
		return
	}

	// 3. 返回标准的分页结构
	c.JSON(http.StatusOK, gin.H{
		"data": users,
		"meta": gin.H{
			"current_page": page,
			"page_size":    pageSize,
			"total":        total,
			"total_pages":  (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// UpdateUser 更新用户信息
func UpdateUser(c *gin.Context) {
	// 1. 获取 URL 中的 ID (例如 /api/user/1)
	// 假设路由是 /api/user/:id，这里先简单点，直接修改“当前登录用户”
	// 因为我们可以从中间件里拿到 userId
	userId, _ := c.Get("userId")

	// 2. 查找用户是否存在
	var user models.User
	if err := common.DB.First(&user, userId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 3. 绑定并验证参数
	var request UpdateUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 4. 更新数据库
	// Model(&user) 告诉 GORM 更新哪条记录
	// Updates 会自动忽略空值 (zero value)。如果你想把字段更新为空，需要用 map[string]interface{}
	common.DB.Model(&user).Updates(models.User{
		Name:  request.Name,
		Email: request.Email,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "更新成功",
		"user":    user,
	})
}

// DeleteUser 删除用户
func DeleteUser(c *gin.Context) {
	userId, _ := c.Get("userId")

	// Unscoped() 可以强制硬删除，不加就是软删除
	if err := common.DB.Delete(&models.User{}, userId).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "用户已注销"})
}
