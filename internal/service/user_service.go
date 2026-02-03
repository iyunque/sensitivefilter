package service

import (
	"errors"
	"time"

	"sensitivefilter/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db *gorm.DB
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// hashPassword 哈希密码
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// checkPassword 检查密码
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Register 用户注册（公开注册）
func (s *UserService) Register(req models.UserRegisterRequest) (*models.UserResponse, error) {
	// 检查用户名是否已存在
	var existingUser models.User
	if err := s.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("邮箱已存在")
	}

	// 哈希密码
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := models.User{
		Username:  req.Username,
		Password:  hashedPassword,
		Email:     req.Email,
		Role:      "user",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// CreateUser 创建用户（管理员创建）
func (s *UserService) CreateUser(req models.UserCreateRequest) (*models.UserResponse, error) {
	// 检查用户名是否已存在
	var existingUser models.User
	if err := s.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("邮箱已存在")
	}

	// 哈希密码
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 设置默认值
	role := req.Role
	if role == "" {
		role = "user"
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	// 创建用户
	user := models.User{
		Username:  req.Username,
		Password:  hashedPassword,
		Email:     req.Email,
		Role:      role,
		IsActive:  isActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// Login 用户登录
func (s *UserService) Login(req models.UserLoginRequest) (*models.UserResponse, error) {
	// 查找用户
	var user models.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 检查用户是否激活
	if !user.IsActive {
		return nil, errors.New("用户已被禁用")
	}

	// 验证密码
	if !checkPassword(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 更新最后登录时间
	user.LastLogin = time.Now()
	s.db.Save(&user)

	response := user.ToResponse()
	return &response, nil
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint) (*models.UserResponse, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	response := user.ToResponse()
	return &response, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *UserService) GetUserByUsername(username string) (*models.UserResponse, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	response := user.ToResponse()
	return &response, nil
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(id uint, req models.UserUpdateRequest) (*models.UserResponse, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 更新字段
	if req.Username != "" && req.Username != user.Username {
		// 检查新用户名是否已存在
		var existingUser models.User
		if err := s.db.Where("username = ? AND id != ?", req.Username, id).First(&existingUser).Error; err == nil {
			return nil, errors.New("用户名已存在")
		}
		user.Username = req.Username
	}

	if req.Email != "" && req.Email != user.Email {
		// 检查新邮箱是否已存在
		var existingUser models.User
		if err := s.db.Where("email = ? AND id != ?", req.Email, id).First(&existingUser).Error; err == nil {
			return nil, errors.New("邮箱已存在")
		}
		user.Email = req.Email
	}

	if req.Role != "" {
		user.Role = req.Role
	}

	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	user.UpdatedAt = time.Now()

	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(id uint, req models.UserChangePasswordRequest) error {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return errors.New("用户不存在")
	}

	// 验证旧密码
	if !checkPassword(req.OldPassword, user.Password) {
		return errors.New("旧密码错误")
	}

	// 哈希新密码
	hashedPassword, err := hashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	user.UpdatedAt = time.Now()

	return s.db.Save(&user).Error
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	// 检查是否是最后一个管理员
	if id == 1 {
		return errors.New("不能删除初始管理员账户")
	}

	return s.db.Delete(&models.User{}, id).Error
}

// ListUsers 获取用户列表
func (s *UserService) ListUsers(page, pageSize int, keyword string) ([]models.UserResponse, int64, error) {
	var users []models.User
	var total int64

	query := s.db.Model(&models.User{})

	// 搜索条件
	if keyword != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 获取总数
	query.Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	// 转换为响应格式
	responses := make([]models.UserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToResponse()
	}

	return responses, total, nil
}

// CreateAdminUser 创建管理员用户（如果不存在）
func (s *UserService) CreateAdminUser() error {
	// 检查是否已存在管理员
	var count int64
	s.db.Model(&models.User{}).Where("role = ?", "admin").Count(&count)

	if count > 0 {
		return nil
	}

	// 创建默认管理员
	hashedPassword, err := hashPassword("admin123")
	if err != nil {
		return err
	}

	admin := models.User{
		Username:  "admin",
		Password:  hashedPassword,
		Email:     "admin@sensitivefilter.com",
		Role:      "admin",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return s.db.Create(&admin).Error
}

// UploadAvatar 上传用户头像
func (s *UserService) UploadAvatar(id uint, avatarBase64 string) (*models.UserResponse, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 这里应该实现头像处理逻辑：
	// 1. 解码Base64字符串
	// 2. 验证图片格式和大小
	// 3. 保存到文件系统或云存储
	// 4. 生成访问URL
	// 5. 更新用户头像字段

	// 暂时简单处理：直接保存Base64字符串（仅用于演示）
	// 在实际项目中，应该将图片保存到文件系统并生成URL
	user.Avatar = avatarBase64
	user.UpdatedAt = time.Now()

	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}
