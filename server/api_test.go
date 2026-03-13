package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"todo-server/config"
	"todo-server/middleware"
	"todo-server/models"
	"todo-server/routes"
	"todo-server/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	testRouter *gin.Engine
	testDB     *gorm.DB
	testCfg    *config.Config
)

func setupTestEnv(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	testCfg = config.Load()
	testCfg.Database.DBName = "todo_app_test"

	// Ensure test database exists
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		testCfg.Database.Username, testCfg.Database.Password,
		testCfg.Database.Host, testCfg.Database.Port)
	initDB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("数据库连接失败: %v", err)
	}
	initDB.Exec("CREATE DATABASE IF NOT EXISTS " + testCfg.Database.DBName + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	sqlDB, _ := initDB.DB()
	sqlDB.Close()

	// Connect to test database
	testDB, err = gorm.Open(mysql.Open(testCfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		t.Fatalf("数据库连接失败: %v", err)
	}

	// Migrate and clean tables
	testDB.AutoMigrate(
		&models.User{},
		&models.Task{},
		&models.Category{},
		&models.Reminder{},
		&models.RepeatRule{},
	)

	// Clean all data before each test run
	testDB.Exec("DELETE FROM repeat_rules")
	testDB.Exec("DELETE FROM reminders")
	testDB.Exec("DELETE FROM tasks")
	testDB.Exec("DELETE FROM categories")
	testDB.Exec("DELETE FROM users")

	testRouter = gin.New()
	testRouter.Use(middleware.CORSMiddleware())

	testRouter.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	routes.SetupRoutes(testRouter, testDB, testCfg)
}

func makeRequest(method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBytes)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req, _ := http.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func parseResponse(w *httptest.ResponseRecorder) models.Response {
	var resp models.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	return resp
}

func registerUser(username, password string) *httptest.ResponseRecorder {
	body := map[string]string{
		"username":         username,
		"password":         password,
		"confirm_password": password,
	}
	return makeRequest("POST", "/api/auth/register", body, "")
}

func loginUser(username, password string) (string, *httptest.ResponseRecorder) {
	body := map[string]interface{}{
		"username": username,
		"password": password,
	}
	w := makeRequest("POST", "/api/auth/login", body, "")
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	return resp.Data.Token, w
}

func registerAndLogin(t *testing.T, username, password string) string {
	t.Helper()
	registerUser(username, password)
	token, _ := loginUser(username, password)
	if token == "" {
		t.Fatalf("登录失败，无法获取 token")
	}
	return token
}

// ==================== 健康检查测试 ====================

func TestHealthCheck(t *testing.T) {
	setupTestEnv(t)

	w := makeRequest("GET", "/health", nil, "")
	if w.Code != 200 {
		t.Errorf("健康检查应返回200，实际返回 %d", w.Code)
	}

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["status"] != "ok" {
		t.Errorf("健康检查状态应为ok，实际为 %s", resp["status"])
	}
}

// ==================== 用户注册测试 ====================

func TestRegister_Success(t *testing.T) {
	setupTestEnv(t)

	w := registerUser("testuser1", "Pass1234")
	if w.Code != 200 {
		t.Errorf("注册应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}

	resp := parseResponse(w)
	if resp.Code != 0 {
		t.Errorf("注册应成功(code=0)，实际 code=%d, message=%s", resp.Code, resp.Message)
	}
}

func TestRegister_DuplicateUsername(t *testing.T) {
	setupTestEnv(t)

	registerUser("testuser1", "Pass1234")
	w := registerUser("testuser1", "Pass5678")

	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("重复用户名注册应失败")
	}
}

func TestRegister_UsernameTooShort(t *testing.T) {
	setupTestEnv(t)

	w := registerUser("abc", "Pass1234")
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("用户名过短注册应失败")
	}
}

func TestRegister_UsernameInvalidChars(t *testing.T) {
	setupTestEnv(t)

	w := registerUser("test@user", "Pass1234")
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("用户名含非法字符注册应失败")
	}
}

func TestRegister_PasswordTooShort(t *testing.T) {
	setupTestEnv(t)

	w := registerUser("testuser2", "Pass1")
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("密码过短注册应失败")
	}
}

func TestRegister_PasswordNoDigit(t *testing.T) {
	setupTestEnv(t)

	w := registerUser("testuser3", "abcdefgh")
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("纯字母密码注册应失败")
	}
}

func TestRegister_PasswordNoLetter(t *testing.T) {
	setupTestEnv(t)

	w := registerUser("testuser4", "12345678")
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("纯数字密码注册应失败")
	}
}

func TestRegister_ConfirmPasswordMismatch(t *testing.T) {
	setupTestEnv(t)

	body := map[string]string{
		"username":         "testuser5",
		"password":         "Pass1234",
		"confirm_password": "Pass5678",
	}
	w := makeRequest("POST", "/api/auth/register", body, "")
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("确认密码不一致注册应失败")
	}
}

func TestRegister_EmptyUsername(t *testing.T) {
	setupTestEnv(t)

	body := map[string]string{
		"username":         "",
		"password":         "Pass1234",
		"confirm_password": "Pass1234",
	}
	w := makeRequest("POST", "/api/auth/register", body, "")
	if w.Code == 200 {
		resp := parseResponse(w)
		if resp.Code == 0 {
			t.Error("空用户名注册应失败")
		}
	}
}

func TestRegister_CreatesDefaultCategory(t *testing.T) {
	setupTestEnv(t)

	registerUser("testuser1", "Pass1234")
	token, _ := loginUser("testuser1", "Pass1234")

	w := makeRequest("GET", "/api/categories", nil, token)
	if w.Code != 200 {
		t.Fatalf("获取分类列表应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Code int               `json:"code"`
		Data []models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if len(resp.Data) == 0 {
		t.Error("注册后应自动创建默认分类")
	}
	if !resp.Data[0].IsDefault {
		t.Error("第一个分类应为默认分类")
	}
}

// ==================== 用户登录测试 ====================

func TestLogin_Success(t *testing.T) {
	setupTestEnv(t)

	registerUser("testuser1", "Pass1234")
	token, w := loginUser("testuser1", "Pass1234")

	if w.Code != 200 {
		t.Errorf("登录应返回200，实际返回 %d", w.Code)
	}
	if token == "" {
		t.Error("登录成功应返回token")
	}
}

func TestLogin_WrongUsername(t *testing.T) {
	setupTestEnv(t)

	_, w := loginUser("nonexistent", "Pass1234")
	if w.Code != 401 {
		t.Errorf("不存在的用户登录应返回401，实际返回 %d", w.Code)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	setupTestEnv(t)

	registerUser("testuser1", "Pass1234")
	_, w := loginUser("testuser1", "WrongPass1")

	if w.Code != 401 {
		t.Errorf("密码错误应返回401，实际返回 %d", w.Code)
	}
}

func TestLogin_AccountLockAfter5Failures(t *testing.T) {
	setupTestEnv(t)

	registerUser("testuser1", "Pass1234")

	// 连续5次输错密码
	for i := 0; i < 5; i++ {
		loginUser("testuser1", "WrongPass1")
	}

	// 第6次尝试应被锁定
	_, w := loginUser("testuser1", "Pass1234")
	if w.Code != 429 {
		t.Errorf("账号锁定后应返回429，实际返回 %d, body: %s", w.Code, w.Body.String())
	}
}

func TestLogin_RememberDays(t *testing.T) {
	setupTestEnv(t)

	registerUser("testuser1", "Pass1234")

	body := map[string]interface{}{
		"username":      "testuser1",
		"password":      "Pass1234",
		"remember_days": 7,
	}
	w := makeRequest("POST", "/api/auth/login", body, "")
	if w.Code != 200 {
		t.Fatalf("免登录7天登录应成功，实际返回 %d", w.Code)
	}

	var resp struct {
		Code int `json:"code"`
		Data struct {
			Token     string `json:"token"`
			ExpiresAt int64  `json:"expires_at"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	expectedExpiry := time.Now().Add(7 * 24 * time.Hour).Unix()
	diff := resp.Data.ExpiresAt - expectedExpiry
	if diff < -60 || diff > 60 {
		t.Errorf("7天免登录的过期时间不正确，差异: %d 秒", diff)
	}
}

func TestLogin_SuccessResetsAttempts(t *testing.T) {
	setupTestEnv(t)

	registerUser("testuser1", "Pass1234")

	// 失败3次
	for i := 0; i < 3; i++ {
		loginUser("testuser1", "WrongPass1")
	}

	// 成功登录重置计数
	_, w := loginUser("testuser1", "Pass1234")
	if w.Code != 200 {
		t.Errorf("正确密码登录应成功，实际返回 %d", w.Code)
	}

	// 再失败4次不应锁定（因为已重置）
	for i := 0; i < 4; i++ {
		loginUser("testuser1", "WrongPass1")
	}

	_, w = loginUser("testuser1", "Pass1234")
	if w.Code != 200 {
		t.Errorf("重置后4次失败不应锁定，实际返回 %d", w.Code)
	}
}

// ==================== 用户退出测试 ====================

func TestLogout_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	w := makeRequest("POST", "/api/auth/logout", nil, token)
	if w.Code != 200 {
		t.Errorf("退出应返回200，实际返回 %d", w.Code)
	}
}

func TestLogout_NoToken(t *testing.T) {
	setupTestEnv(t)

	w := makeRequest("POST", "/api/auth/logout", nil, "")
	if w.Code != 401 {
		t.Errorf("无Token退出应返回401，实际返回 %d", w.Code)
	}
}

// ==================== 修改密码测试 ====================

func TestChangePassword_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	body := map[string]string{
		"old_password":     "Pass1234",
		"new_password":     "NewPass567",
		"confirm_password": "NewPass567",
	}
	w := makeRequest("PUT", "/api/user/password", body, token)
	if w.Code != 200 {
		t.Errorf("修改密码应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}

	// 旧密码不能登录
	_, w = loginUser("testuser1", "Pass1234")
	if w.Code == 200 {
		resp := parseResponse(w)
		if resp.Code == 0 {
			t.Error("旧密码不应能登录")
		}
	}

	// 新密码可以登录
	_, w = loginUser("testuser1", "NewPass567")
	if w.Code != 200 {
		t.Errorf("新密码应能登录，实际返回 %d", w.Code)
	}
}

func TestChangePassword_WrongOldPassword(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	body := map[string]string{
		"old_password":     "WrongOld1",
		"new_password":     "NewPass567",
		"confirm_password": "NewPass567",
	}
	w := makeRequest("PUT", "/api/user/password", body, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("原密码错误时修改应失败")
	}
}

func TestChangePassword_InvalidNewPassword(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	body := map[string]string{
		"old_password":     "Pass1234",
		"new_password":     "12345678",
		"confirm_password": "12345678",
	}
	w := makeRequest("PUT", "/api/user/password", body, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("纯数字新密码应被拒绝")
	}
}

func TestChangePassword_NoAuth(t *testing.T) {
	setupTestEnv(t)

	body := map[string]string{
		"old_password":     "Pass1234",
		"new_password":     "NewPass567",
		"confirm_password": "NewPass567",
	}
	w := makeRequest("PUT", "/api/user/password", body, "")
	if w.Code != 401 {
		t.Errorf("未认证修改密码应返回401，实际返回 %d", w.Code)
	}
}

// ==================== 权限验证测试 ====================

func TestAuth_NoToken(t *testing.T) {
	setupTestEnv(t)

	endpoints := []struct {
		method string
		path   string
	}{
		{"GET", "/api/tasks"},
		{"POST", "/api/tasks"},
		{"GET", "/api/categories"},
		{"POST", "/api/categories"},
		{"GET", "/api/stats/overview"},
	}

	for _, ep := range endpoints {
		w := makeRequest(ep.method, ep.path, nil, "")
		if w.Code != 401 {
			t.Errorf("%s %s 无Token应返回401，实际返回 %d", ep.method, ep.path, w.Code)
		}
	}
}

func TestAuth_InvalidToken(t *testing.T) {
	setupTestEnv(t)

	w := makeRequest("GET", "/api/tasks", nil, "invalid.token.here")
	if w.Code != 401 {
		t.Errorf("无效Token应返回401，实际返回 %d", w.Code)
	}
}

func TestAuth_ExpiredToken(t *testing.T) {
	setupTestEnv(t)

	// 生成一个过期的Token
	token, _, err := utils.GenerateToken(1, "test", testCfg.JWT.Secret, -1*time.Hour)
	if err != nil {
		t.Fatalf("生成Token失败: %v", err)
	}

	w := makeRequest("GET", "/api/tasks", nil, token)
	if w.Code != 401 {
		t.Errorf("过期Token应返回401，实际返回 %d", w.Code)
	}
}

// ==================== 任务 CRUD 测试 ====================

func TestTask_Create_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	body := map[string]interface{}{
		"title": "测试任务",
	}
	w := makeRequest("POST", "/api/tasks", body, token)
	if w.Code != 200 {
		t.Errorf("创建任务应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Code int        `json:"code"`
		Data models.Task `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.Title != "测试任务" {
		t.Errorf("任务标题应为'测试任务'，实际为 '%s'", resp.Data.Title)
	}
	if resp.Data.Status != "pending" {
		t.Errorf("新任务状态应为pending，实际为 '%s'", resp.Data.Status)
	}
	if resp.Data.Priority != 2 {
		t.Errorf("默认优先级应为2，实际为 %d", resp.Data.Priority)
	}
}

func TestTask_Create_AllFields(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	dueTime := time.Now().Add(48 * time.Hour).Format(time.RFC3339)
	body := map[string]interface{}{
		"title":       "紧急任务",
		"description": "这是一个紧急任务的描述",
		"priority":    1,
		"due_time":    dueTime,
	}
	w := makeRequest("POST", "/api/tasks", body, token)
	if w.Code != 200 {
		t.Errorf("创建任务应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Code int        `json:"code"`
		Data models.Task `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.Priority != 1 {
		t.Errorf("优先级应为1，实际为 %d", resp.Data.Priority)
	}
	if resp.Data.Description != "这是一个紧急任务的描述" {
		t.Errorf("描述不匹配")
	}
}

func TestTask_Create_EmptyTitle(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	body := map[string]interface{}{
		"title": "",
	}
	w := makeRequest("POST", "/api/tasks", body, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("空标题创建任务应失败")
	}
}

func TestTask_Create_NoAuth(t *testing.T) {
	setupTestEnv(t)

	body := map[string]interface{}{
		"title": "测试任务",
	}
	w := makeRequest("POST", "/api/tasks", body, "")
	if w.Code != 401 {
		t.Errorf("未认证创建任务应返回401，实际返回 %d", w.Code)
	}
}

func TestTask_GetByID_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	// Create a task
	body := map[string]interface{}{"title": "获取测试"}
	makeRequest("POST", "/api/tasks", body, token)

	// Get task list to find the ID
	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)

	if len(listResp.Data.Tasks) == 0 {
		t.Fatal("任务列表为空")
	}

	taskID := listResp.Data.Tasks[0].ID
	w = makeRequest("GET", fmt.Sprintf("/api/tasks/%d", taskID), nil, token)
	if w.Code != 200 {
		t.Errorf("获取任务详情应返回200，实际返回 %d", w.Code)
	}
}

func TestTask_GetByID_NotFound(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	w := makeRequest("GET", "/api/tasks/99999", nil, token)
	if w.Code != 404 {
		t.Errorf("获取不存在的任务应返回404，实际返回 %d", w.Code)
	}
}

func TestTask_GetByID_DataIsolation(t *testing.T) {
	setupTestEnv(t)

	// User A creates a task
	tokenA := registerAndLogin(t, "userA_iso", "Pass1234")
	body := map[string]interface{}{"title": "用户A的任务"}
	makeRequest("POST", "/api/tasks", body, tokenA)

	w := makeRequest("GET", "/api/tasks", nil, tokenA)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	taskID := listResp.Data.Tasks[0].ID

	// User B tries to access
	tokenB := registerAndLogin(t, "userB_iso", "Pass1234")
	w = makeRequest("GET", fmt.Sprintf("/api/tasks/%d", taskID), nil, tokenB)
	if w.Code == 200 {
		resp := parseResponse(w)
		if resp.Code == 0 {
			t.Error("用户B不应能访问用户A的任务")
		}
	}
}

func TestTask_List_Default(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	// Create multiple tasks
	for i := 1; i <= 3; i++ {
		body := map[string]interface{}{
			"title": fmt.Sprintf("任务%d", i),
		}
		makeRequest("POST", "/api/tasks", body, token)
	}

	w := makeRequest("GET", "/api/tasks", nil, token)
	if w.Code != 200 {
		t.Fatalf("获取任务列表应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Code int `json:"code"`
		Data struct {
			Tasks    []models.Task `json:"tasks"`
			Total    int64         `json:"total"`
			Page     int           `json:"page"`
			PageSize int           `json:"page_size"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.Total != 3 {
		t.Errorf("应有3个任务，实际 %d", resp.Data.Total)
	}
	if resp.Data.Page != 1 {
		t.Errorf("默认页码应为1，实际 %d", resp.Data.Page)
	}
}

func TestTask_List_FilterByStatus(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	// Create and complete one task
	body := map[string]interface{}{"title": "待完成任务"}
	makeRequest("POST", "/api/tasks", body, token)
	body = map[string]interface{}{"title": "要完成的任务"}
	makeRequest("POST", "/api/tasks", body, token)

	// Get task IDs
	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)

	if len(listResp.Data.Tasks) > 0 {
		taskID := listResp.Data.Tasks[0].ID
		makeRequest("PUT", fmt.Sprintf("/api/tasks/%d/complete", taskID), nil, token)
	}

	// Filter pending
	w = makeRequest("GET", "/api/tasks?status=pending", nil, token)
	var pendingResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
			Total int64         `json:"total"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &pendingResp)

	if pendingResp.Data.Total != 1 {
		t.Errorf("待完成任务应有1个，实际 %d", pendingResp.Data.Total)
	}

	// Filter completed
	w = makeRequest("GET", "/api/tasks?status=completed", nil, token)
	var completedResp struct {
		Data struct {
			Total int64 `json:"total"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &completedResp)

	if completedResp.Data.Total != 1 {
		t.Errorf("已完成任务应有1个，实际 %d", completedResp.Data.Total)
	}
}

func TestTask_List_Search(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "项目报告"}, token)
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "日常工作"}, token)

	w := makeRequest("GET", "/api/tasks?search=报告", nil, token)
	var resp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
			Total int64         `json:"total"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.Total != 1 {
		t.Errorf("搜索'报告'应返回1个结果，实际 %d", resp.Data.Total)
	}
}

func TestTask_List_SortByPriority(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	p0 := 0
	p3 := 3
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "低优先级", "priority": p3}, token)
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "紧急", "priority": p0}, token)

	w := makeRequest("GET", "/api/tasks?sort_by=priority&sort_order=asc", nil, token)
	var resp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if len(resp.Data.Tasks) >= 2 {
		if resp.Data.Tasks[0].Priority > resp.Data.Tasks[1].Priority {
			t.Error("按优先级升序排序失败，P0应在P3之前")
		}
	}
}

func TestTask_List_Pagination(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	for i := 0; i < 5; i++ {
		makeRequest("POST", "/api/tasks", map[string]interface{}{"title": fmt.Sprintf("任务%d", i)}, token)
	}

	w := makeRequest("GET", "/api/tasks?page=1&page_size=2", nil, token)
	var resp struct {
		Data struct {
			Tasks    []models.Task `json:"tasks"`
			Total    int64         `json:"total"`
			PageSize int           `json:"page_size"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if len(resp.Data.Tasks) != 2 {
		t.Errorf("分页每页2条应返回2条，实际 %d", len(resp.Data.Tasks))
	}
	if resp.Data.Total != 5 {
		t.Errorf("总数应为5，实际 %d", resp.Data.Total)
	}
}

func TestTask_Update_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "原始标题"}, token)

	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	taskID := listResp.Data.Tasks[0].ID

	updateBody := map[string]interface{}{
		"title":    "更新后的标题",
		"priority": 0,
	}
	w = makeRequest("PUT", fmt.Sprintf("/api/tasks/%d", taskID), updateBody, token)
	if w.Code != 200 {
		t.Errorf("更新任务应返回200，实际返回 %d", w.Code)
	}

	var updateResp struct {
		Data models.Task `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &updateResp)

	if updateResp.Data.Title != "更新后的标题" {
		t.Errorf("标题应更新为'更新后的标题'，实际为 '%s'", updateResp.Data.Title)
	}
	if updateResp.Data.Priority != 0 {
		t.Errorf("优先级应更新为0，实际为 %d", updateResp.Data.Priority)
	}
}

func TestTask_Update_OtherUserTask(t *testing.T) {
	setupTestEnv(t)

	tokenA := registerAndLogin(t, "userA_upd", "Pass1234")
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "A的任务"}, tokenA)

	w := makeRequest("GET", "/api/tasks", nil, tokenA)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	taskID := listResp.Data.Tasks[0].ID

	tokenB := registerAndLogin(t, "userB_upd", "Pass1234")
	w = makeRequest("PUT", fmt.Sprintf("/api/tasks/%d", taskID), map[string]interface{}{"title": "被B修改"}, tokenB)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("不应能修改其他用户的任务")
	}
}

func TestTask_Delete_SoftDelete(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "要删除的任务"}, token)

	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	taskID := listResp.Data.Tasks[0].ID

	w = makeRequest("DELETE", fmt.Sprintf("/api/tasks/%d", taskID), nil, token)
	if w.Code != 200 {
		t.Errorf("删除任务应返回200，实际返回 %d", w.Code)
	}

	// 默认列表不应包含
	w = makeRequest("GET", "/api/tasks", nil, token)
	json.Unmarshal(w.Body.Bytes(), &listResp)
	if len(listResp.Data.Tasks) != 0 {
		t.Error("软删除后默认列表不应包含该任务")
	}

	// 已删除列表应包含
	w = makeRequest("GET", "/api/tasks?status=deleted", nil, token)
	var deletedResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
			Total int64         `json:"total"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &deletedResp)
	if deletedResp.Data.Total != 1 {
		t.Errorf("已删除列表应有1个任务，实际 %d", deletedResp.Data.Total)
	}
}

func TestTask_Complete_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "要完成的任务"}, token)

	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	taskID := listResp.Data.Tasks[0].ID

	w = makeRequest("PUT", fmt.Sprintf("/api/tasks/%d/complete", taskID), nil, token)
	if w.Code != 200 {
		t.Errorf("完成任务应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Data models.Task `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.Status != "completed" {
		t.Errorf("完成后状态应为completed，实际为 '%s'", resp.Data.Status)
	}
	if resp.Data.CompletedAt == nil {
		t.Error("完成后应记录completed_at时间")
	}
}

func TestTask_Restore_Completed(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "要恢复的任务"}, token)

	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	taskID := listResp.Data.Tasks[0].ID

	// Complete then restore
	makeRequest("PUT", fmt.Sprintf("/api/tasks/%d/complete", taskID), nil, token)
	w = makeRequest("PUT", fmt.Sprintf("/api/tasks/%d/restore", taskID), nil, token)
	if w.Code != 200 {
		t.Errorf("恢复任务应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Data models.Task `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.Status != "pending" {
		t.Errorf("恢复后状态应为pending，实际为 '%s'", resp.Data.Status)
	}
}

func TestTask_Restore_Deleted(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "要恢复的删除任务"}, token)

	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	taskID := listResp.Data.Tasks[0].ID

	// Delete then restore
	makeRequest("DELETE", fmt.Sprintf("/api/tasks/%d", taskID), nil, token)
	w = makeRequest("PUT", fmt.Sprintf("/api/tasks/%d/restore", taskID), nil, token)
	if w.Code != 200 {
		t.Errorf("恢复删除任务应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Data models.Task `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.IsDeleted {
		t.Error("恢复后 is_deleted 应为 false")
	}
}

// ==================== 分类 CRUD 测试 ====================

func TestCategory_Create_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	body := map[string]interface{}{
		"name":  "工作",
		"color": "#ff4d4f",
	}
	w := makeRequest("POST", "/api/categories", body, token)
	if w.Code != 200 {
		t.Errorf("创建分类应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Code int             `json:"code"`
		Data models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.Name != "工作" {
		t.Errorf("分类名称应为'工作'，实际为 '%s'", resp.Data.Name)
	}
	if resp.Data.Color != "#ff4d4f" {
		t.Errorf("分类颜色应为'#ff4d4f'，实际为 '%s'", resp.Data.Color)
	}
}

func TestCategory_Create_DuplicateName(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	body := map[string]interface{}{"name": "工作", "color": "#ff4d4f"}
	makeRequest("POST", "/api/categories", body, token)

	w := makeRequest("POST", "/api/categories", body, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("重复名称创建分类应失败")
	}
}

func TestCategory_List(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/categories", map[string]interface{}{"name": "工作", "color": "#ff4d4f"}, token)

	w := makeRequest("GET", "/api/categories", nil, token)
	if w.Code != 200 {
		t.Fatalf("获取分类列表应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Data []models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	// Should have default + "工作"
	if len(resp.Data) < 2 {
		t.Errorf("应至少有2个分类（默认+工作），实际 %d", len(resp.Data))
	}
	if !resp.Data[0].IsDefault {
		t.Error("默认分类应排在第一位")
	}
}

func TestCategory_Update_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/categories", map[string]interface{}{"name": "工作", "color": "#ff4d4f"}, token)

	w := makeRequest("GET", "/api/categories", nil, token)
	var listResp struct {
		Data []models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)

	// Find the non-default category
	var catID uint
	for _, c := range listResp.Data {
		if !c.IsDefault {
			catID = c.ID
			break
		}
	}

	updateBody := map[string]interface{}{"name": "生活", "color": "#52c41a"}
	w = makeRequest("PUT", fmt.Sprintf("/api/categories/%d", catID), updateBody, token)
	if w.Code != 200 {
		t.Errorf("更新分类应返回200，实际返回 %d", w.Code)
	}
}

func TestCategory_Update_DefaultCategory(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	w := makeRequest("GET", "/api/categories", nil, token)
	var listResp struct {
		Data []models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)

	var defaultID uint
	for _, c := range listResp.Data {
		if c.IsDefault {
			defaultID = c.ID
			break
		}
	}

	w = makeRequest("PUT", fmt.Sprintf("/api/categories/%d", defaultID), map[string]interface{}{"name": "新名称"}, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("不应能编辑默认分类")
	}
}

func TestCategory_Delete_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/categories", map[string]interface{}{"name": "临时分类", "color": "#ccc"}, token)

	w := makeRequest("GET", "/api/categories", nil, token)
	var listResp struct {
		Data []models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)

	var catID uint
	for _, c := range listResp.Data {
		if !c.IsDefault {
			catID = c.ID
			break
		}
	}

	w = makeRequest("DELETE", fmt.Sprintf("/api/categories/%d", catID), nil, token)
	if w.Code != 200 {
		t.Errorf("删除分类应返回200，实际返回 %d", w.Code)
	}
}

func TestCategory_Delete_DefaultCategory(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	w := makeRequest("GET", "/api/categories", nil, token)
	var listResp struct {
		Data []models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)

	var defaultID uint
	for _, c := range listResp.Data {
		if c.IsDefault {
			defaultID = c.ID
			break
		}
	}

	w = makeRequest("DELETE", fmt.Sprintf("/api/categories/%d", defaultID), nil, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("不应能删除默认分类")
	}
}

func TestCategory_Delete_MovesTasksToDefault(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	// Create a category
	makeRequest("POST", "/api/categories", map[string]interface{}{"name": "要删的分类", "color": "#ccc"}, token)

	w := makeRequest("GET", "/api/categories", nil, token)
	var listResp struct {
		Data []models.Category `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)

	var catID, defaultID uint
	for _, c := range listResp.Data {
		if c.IsDefault {
			defaultID = c.ID
		} else {
			catID = c.ID
		}
	}

	// Create a task in this category
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "分类任务", "category_id": catID}, token)

	// Delete the category
	makeRequest("DELETE", fmt.Sprintf("/api/categories/%d", catID), nil, token)

	// Check task moved to default
	w = makeRequest("GET", "/api/tasks", nil, token)
	var taskResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &taskResp)

	if len(taskResp.Data.Tasks) > 0 && taskResp.Data.Tasks[0].CategoryID != nil {
		if *taskResp.Data.Tasks[0].CategoryID != defaultID {
			t.Errorf("删除分类后任务应归入默认分类(ID=%d)，实际为 %d", defaultID, *taskResp.Data.Tasks[0].CategoryID)
		}
	}
}

// ==================== 统计接口测试 ====================

func TestStats_Overview(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	// Create tasks
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "任务1"}, token)
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "任务2"}, token)
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "任务3"}, token)

	// Complete one
	w := makeRequest("GET", "/api/tasks", nil, token)
	var listResp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &listResp)
	if len(listResp.Data.Tasks) > 0 {
		makeRequest("PUT", fmt.Sprintf("/api/tasks/%d/complete", listResp.Data.Tasks[0].ID), nil, token)
	}

	w = makeRequest("GET", "/api/stats/overview", nil, token)
	if w.Code != 200 {
		t.Errorf("统计总览应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Code int `json:"code"`
		Data struct {
			TotalTasks     int64   `json:"total_tasks"`
			CompletedTasks int64   `json:"completed_tasks"`
			PendingTasks   int64   `json:"pending_tasks"`
			CompletionRate float64 `json:"completion_rate"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.TotalTasks != 3 {
		t.Errorf("总任务数应为3，实际 %d", resp.Data.TotalTasks)
	}
	if resp.Data.CompletedTasks != 1 {
		t.Errorf("已完成任务数应为1，实际 %d", resp.Data.CompletedTasks)
	}
	if resp.Data.PendingTasks != 2 {
		t.Errorf("待完成任务数应为2，实际 %d", resp.Data.PendingTasks)
	}
}

func TestStats_Overview_Empty(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	w := makeRequest("GET", "/api/stats/overview", nil, token)
	var resp struct {
		Data struct {
			TotalTasks     int64   `json:"total_tasks"`
			CompletionRate float64 `json:"completion_rate"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.TotalTasks != 0 {
		t.Errorf("无任务时总数应为0，实际 %d", resp.Data.TotalTasks)
	}
	if resp.Data.CompletionRate != 0 {
		t.Errorf("无任务时完成率应为0，实际 %f", resp.Data.CompletionRate)
	}
}

func TestStats_Category(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "默认分类任务"}, token)

	w := makeRequest("GET", "/api/stats/category", nil, token)
	if w.Code != 200 {
		t.Errorf("分类统计应返回200，实际返回 %d", w.Code)
	}
}

func TestStats_Trend(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "趋势测试任务"}, token)

	w := makeRequest("GET", "/api/stats/trend?days=7", nil, token)
	if w.Code != 200 {
		t.Errorf("趋势统计应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Data []struct {
			Date           string `json:"date"`
			CompletedCount int64  `json:"completed_count"`
			CreatedCount   int64  `json:"created_count"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if len(resp.Data) != 7 {
		t.Errorf("7天趋势应返回7条数据，实际 %d", len(resp.Data))
	}
}

func TestStats_Priority(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")

	w := makeRequest("GET", "/api/stats/priority", nil, token)
	if w.Code != 200 {
		t.Errorf("优先级统计应返回200，实际返回 %d", w.Code)
	}

	var resp struct {
		Data []struct {
			Priority     int    `json:"priority"`
			PriorityName string `json:"priority_name"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if len(resp.Data) != 4 {
		t.Errorf("优先级统计应返回4个等级，实际 %d", len(resp.Data))
	}
}

func TestStats_DataIsolation(t *testing.T) {
	setupTestEnv(t)

	tokenA := registerAndLogin(t, "userA_stat", "Pass1234")
	tokenB := registerAndLogin(t, "userB_stat", "Pass1234")

	// User A creates 3 tasks
	for i := 0; i < 3; i++ {
		makeRequest("POST", "/api/tasks", map[string]interface{}{"title": fmt.Sprintf("A的任务%d", i)}, tokenA)
	}

	// User B creates 1 task
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": "B的任务"}, tokenB)

	// Check user B's stats
	w := makeRequest("GET", "/api/stats/overview", nil, tokenB)
	var resp struct {
		Data struct {
			TotalTasks int64 `json:"total_tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Data.TotalTasks != 1 {
		t.Errorf("用户B的任务总数应为1，实际 %d", resp.Data.TotalTasks)
	}
}

// ==================== 提醒测试 ====================

func createTaskAndGetID(t *testing.T, token string, title string) uint {
	t.Helper()
	makeRequest("POST", "/api/tasks", map[string]interface{}{"title": title}, token)
	w := makeRequest("GET", "/api/tasks?search="+title, nil, token)
	var resp struct {
		Data struct {
			Tasks []models.Task `json:"tasks"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Data.Tasks) == 0 {
		t.Fatalf("创建任务失败")
	}
	return resp.Data.Tasks[0].ID
}

func TestReminder_Create_Success(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")
	taskID := createTaskAndGetID(t, token, "提醒测试任务")

	remindTime := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	body := map[string]interface{}{
		"remind_time": remindTime,
	}
	w := makeRequest("POST", fmt.Sprintf("/api/tasks/%d/reminders", taskID), body, token)
	if w.Code != 200 {
		t.Errorf("创建提醒应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}
}

func TestReminder_MaxThree(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")
	taskID := createTaskAndGetID(t, token, "提醒上限测试")

	for i := 1; i <= 3; i++ {
		remindTime := time.Now().Add(time.Duration(i) * 24 * time.Hour).Format(time.RFC3339)
		makeRequest("POST", fmt.Sprintf("/api/tasks/%d/reminders", taskID), map[string]interface{}{"remind_time": remindTime}, token)
	}

	// Fourth should fail
	remindTime := time.Now().Add(4 * 24 * time.Hour).Format(time.RFC3339)
	w := makeRequest("POST", fmt.Sprintf("/api/tasks/%d/reminders", taskID), map[string]interface{}{"remind_time": remindTime}, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("第4个提醒应创建失败")
	}
}

func TestReminder_ListByTask(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")
	taskID := createTaskAndGetID(t, token, "提醒列表测试")

	remindTime := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	makeRequest("POST", fmt.Sprintf("/api/tasks/%d/reminders", taskID), map[string]interface{}{"remind_time": remindTime}, token)

	w := makeRequest("GET", fmt.Sprintf("/api/tasks/%d/reminders", taskID), nil, token)
	if w.Code != 200 {
		t.Errorf("获取提醒列表应返回200，实际返回 %d", w.Code)
	}
}

// ==================== 重复规则测试 ====================

func TestRepeatRule_Create_Daily(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")
	taskID := createTaskAndGetID(t, token, "每日重复任务")

	body := map[string]interface{}{
		"repeat_type":   "daily",
		"repeat_config": "{}",
	}
	w := makeRequest("POST", fmt.Sprintf("/api/tasks/%d/repeat", taskID), body, token)
	if w.Code != 200 {
		t.Errorf("创建每日重复规则应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}
}

func TestRepeatRule_Create_Weekly(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")
	taskID := createTaskAndGetID(t, token, "每周重复任务")

	body := map[string]interface{}{
		"repeat_type":   "weekly",
		"repeat_config": `{"weekdays":[1,3,5]}`,
	}
	w := makeRequest("POST", fmt.Sprintf("/api/tasks/%d/repeat", taskID), body, token)
	if w.Code != 200 {
		t.Errorf("创建每周重复规则应返回200，实际返回 %d, body: %s", w.Code, w.Body.String())
	}
}

func TestRepeatRule_Create_Duplicate(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")
	taskID := createTaskAndGetID(t, token, "重复规则重复创建")

	body := map[string]interface{}{
		"repeat_type":   "daily",
		"repeat_config": "{}",
	}
	makeRequest("POST", fmt.Sprintf("/api/tasks/%d/repeat", taskID), body, token)

	w := makeRequest("POST", fmt.Sprintf("/api/tasks/%d/repeat", taskID), body, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("重复创建规则应失败")
	}
}

func TestRepeatRule_Create_InvalidType(t *testing.T) {
	setupTestEnv(t)

	token := registerAndLogin(t, "testuser1", "Pass1234")
	taskID := createTaskAndGetID(t, token, "无效重复类型")

	body := map[string]interface{}{
		"repeat_type": "invalid",
	}
	w := makeRequest("POST", fmt.Sprintf("/api/tasks/%d/repeat", taskID), body, token)
	resp := parseResponse(w)
	if resp.Code == 0 {
		t.Error("无效重复类型应创建失败")
	}
}
