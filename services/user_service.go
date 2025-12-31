package services

import (
	"errors"
	"my-go-api/common"
	"my-go-api/models"
	"my-go-api/utils"

	"golang.org/x/crypto/bcrypt"
)

// 定义一个空的结构体，类似于 Laravel 的 Service 类
// 以后如果需要依赖注入（比如注入日志组件），可以放在这个结构体里
type UserService struct{}

// Register 注册逻辑
func (s *UserService) Register(name, email, password string) (*models.User, error) {
	// 1. 检查邮箱是否已存在 (业务逻辑)
	var count int64
	common.DB.Model(&models.User{}).Where("email=?", email).Count(&count)
	if count > 0 {
		return nil, errors.New("邮箱已被注册")
	}

	// 2. 创建用户对象
	user := models.User{
		Name:     name,
		Email:    email,
		Password: password,
	}

	// 3. 入库
	if err := common.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// Login 登录逻辑 (返回 Token 和 User)
func (s *UserService) Login(email, password string) (string, *models.User, error) {
	var user models.User

	// 1. 查找用户
	if err := common.DB.Where("email=?", email).First(&user).Error; err != nil {
		return "", nil, errors.New("账号不存在")
	}

	// 2. 校验密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, errors.New("密码或账号错误")
	}

	// 3. 生成 Token (这也是业务逻辑的一部分)
	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		return "", nil, errors.New("Token 生成失败")
	}

	return token, &user, nil
}
