package handlers

import (
	"time"

	"wavecho/server/config"
	"wavecho/server/internal/models"
	"wavecho/server/internal/services"
	"wavecho/server/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *services.AuthService
	userService *services.UserService
	config      *config.Config
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *services.AuthService, userService *services.UserService, config *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
		config:      config,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username  string `json:"username" validate:"required,min=3,max=20"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=6"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         models.UserResponse `json:"user"`
	ExpiresIn    int64        `json:"expires_in"`
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录接口
// @Tags auth
// @Accept json
// @Produce json
// @Param body body LoginRequest true "登录信息"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusBadRequest,
			"message": "请求参数解析失败",
			"error":   err.Error(),
		})
	}

	// 验证用户凭据
	user, err := h.authService.ValidateUser(req.Username, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusUnauthorized,
			"message": "用户名或密码错误",
		})
	}

	// 生成 JWT token
	accessToken, refreshToken, err := h.generateTokens(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusInternalServerError,
			"message": "生成令牌失败",
		})
	}

	// 更新最后登录时间
	h.userService.UpdateLastLogin(user.ID)

	// 返回响应
	response := AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user.ToResponse(),
		ExpiresIn:    int64(h.config.JWT.ExpireHours * 3600),
	}

	return c.JSON(fiber.Map{
		"success": true,
		"code":    200,
		"message": "登录成功",
		"data":    response,
		"timestamp": utils.GetCurrentTime(),
		"requestId": utils.GenerateRequestID(),
	})
}

// Register 用户注册
// @Summary 用户注册
// @Description 用户注册接口
// @Tags auth
// @Accept json
// @Produce json
// @Param body body RegisterRequest true "注册信息"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusBadRequest,
			"message": "请求参数解析失败",
			"error":   err.Error(),
		})
	}

	// 验证用户名和邮箱是否已存在
	if h.userService.ExistsByUsername(req.Username) {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusConflict,
			"message": "用户名已存在",
		})
	}

	if h.userService.ExistsByEmail(req.Email) {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusConflict,
			"message": "邮箱已存在",
		})
	}

	// 创建用户
	user, err := h.authService.CreateUser(req.Username, req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusInternalServerError,
			"message": "创建用户失败",
			"error":   err.Error(),
		})
	}

	// 生成 JWT token
	accessToken, refreshToken, err := h.generateTokens(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusInternalServerError,
			"message": "生成令牌失败",
		})
	}

	// 返回响应
	response := AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user.ToResponse(),
		ExpiresIn:    int64(h.config.JWT.ExpireHours * 3600),
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"code":    201,
		"message": "注册成功",
		"data":    response,
		"timestamp": utils.GetCurrentTime(),
		"requestId": utils.GenerateRequestID(),
	})
}

// Refresh 刷新令牌
// @Summary 刷新令牌
// @Description 使用刷新令牌获取新的访问令牌
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer 刷新令牌"
// @Success 200 {object} AuthResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	// 从请求头获取刷新令牌
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusUnauthorized,
			"message": "缺少刷新令牌",
		})
	}

	// 验证刷新令牌
	userID, err := h.validateRefreshToken(authHeader)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusUnauthorized,
			"message": "无效的刷新令牌",
		})
	}

	// 生成新的令牌
	accessToken, refreshToken, err := h.generateTokens(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusInternalServerError,
			"message": "生成令牌失败",
		})
	}

	// 获取用户信息
	user, err := h.userService.GetByID(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"code":    fiber.StatusInternalServerError,
			"message": "获取用户信息失败",
		})
	}

	// 返回响应
	response := AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user.ToResponse(),
		ExpiresIn:    int64(h.config.JWT.ExpireHours * 3600),
	}

	return c.JSON(fiber.Map{
		"success": true,
		"code":    200,
		"message": "令牌刷新成功",
		"data":    response,
		"timestamp": utils.GetCurrentTime(),
		"requestId": utils.GenerateRequestID(),
	})
}

// Logout 用户登出
// @Summary 用户登出
// @Description 用户登出接口
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer 访问令牌"
// @Success 200 {object} SuccessResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// 获取用户 ID
	userID := c.Locals("user_id").(string)

	// 这里可以添加令牌黑名单逻辑
	// h.authService.BlacklistToken(token)

	return c.JSON(fiber.Map{
		"success": true,
		"code":    200,
		"message": "登出成功",
		"timestamp": utils.GetCurrentTime(),
		"requestId": utils.GenerateRequestID(),
	})
}

// generateTokens 生成访问令牌和刷新令牌
func (h *AuthHandler) generateTokens(userID string) (string, string, error) {
	// 生成访问令牌
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"type":    "access",
		"exp":     time.Now().Add(time.Duration(h.config.JWT.ExpireHours) * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})

	// 生成刷新令牌
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"exp":     time.Now().Add(time.Duration(h.config.JWT.RefreshHours) * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})

	// 签名令牌
	accessTokenString, err := accessToken.SignedString([]byte(h.config.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	refreshTokenString, err := refreshToken.SignedString([]byte(h.config.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}

// validateRefreshToken 验证刷新令牌
func (h *AuthHandler) validateRefreshToken(authHeader string) (string, error) {
	// 提取令牌
	tokenString := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString = authHeader[7:]
	}

	// 解析令牌
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(h.config.JWT.Secret), nil
	})

	if err != nil || !token.Valid {
		return "", err
	}

	// 验证令牌类型
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", jwt.ErrInvalidType
	}

	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != "refresh" {
		return "", jwt.ErrInvalidType
	}

	// 获取用户 ID
	userID, ok := claims["user_id"].(string)
	if !ok {
		return "", jwt.ErrInvalidType
	}

	return userID, nil
}
