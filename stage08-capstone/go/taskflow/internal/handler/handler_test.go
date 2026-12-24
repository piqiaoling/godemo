package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"godemo/stage08-capstone/go/taskflow/internal/events"
	"godemo/stage08-capstone/go/taskflow/internal/repository"
	"godemo/stage08-capstone/go/taskflow/internal/service"
)

func setup(t *testing.T) http.Handler {
	t.Helper()
	repo, err := repository.Open("file:tf_handler_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	bus := events.NewBus(context.Background(), 16, func(ctx context.Context, e events.Event) {
		_ = repo.CreateNotification(ctx, e.UserID, e.TaskID, "done")
	})
	t.Cleanup(bus.Close)
	svc := service.New(repo, bus, "test-secret")
	return NewRouter(svc, "test-secret")
}

func do(r http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r.ServeHTTP(w, req)
	return w
}

func TestContract(t *testing.T) {
	before := runtime.NumGoroutine()
	r := setup(t)

	if w := do(r, "GET", "/healthz", "", ""); w.Code != 200 || w.Body.String() != "ok" {
		t.Fatalf("healthz: %d", w.Code)
	}
	if w := do(r, "GET", "/api/v1/me", "", ""); w.Code != 401 {
		t.Fatalf("未认证应 401, 得到 %d", w.Code)
	}
	if w := do(r, "POST", "/api/v1/auth/register", "", `{"email":"bad","name":"A","password":"123456"}`); w.Code != 400 {
		t.Fatalf("非法邮箱应 400, 得到 %d", w.Code)
	}
	if w := do(r, "POST", "/api/v1/auth/register", "", `{"email":"a@b.com","name":"Alice","password":"123456"}`); w.Code != 201 {
		t.Fatalf("注册: %d %s", w.Code, w.Body.String())
	}
	if w := do(r, "POST", "/api/v1/auth/register", "", `{"email":"a@b.com","name":"Alice","password":"123456"}`); w.Code != 409 {
		t.Fatalf("重复注册应 409, 得到 %d", w.Code)
	}
	if w := do(r, "POST", "/api/v1/auth/login", "", `{"email":"a@b.com","password":"wrong"}`); w.Code != 401 {
		t.Fatalf("错误密码应 401, 得到 %d", w.Code)
	}
	login := do(r, "POST", "/api/v1/auth/login", "", `{"email":"a@b.com","password":"123456"}`)
	if login.Code != 200 {
		t.Fatalf("登录: %d %s", login.Code, login.Body.String())
	}
	var lr struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(login.Body.Bytes(), &lr)
	token := lr.Token
	if token == "" {
		t.Fatal("缺少 token")
	}
	if w := do(r, "GET", "/api/v1/me", token, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "a@b.com") {
		t.Fatalf("me: %d %s", w.Code, w.Body.String())
	}

	// 创建任务
	if w := do(r, "POST", "/api/v1/tasks", token, `{"title":""}`); w.Code != 400 {
		t.Fatalf("空标题应 400, 得到 %d", w.Code)
	}
	created := do(r, "POST", "/api/v1/tasks", token,
		`{"title":"写契约测试","description":"详细","priority":2,"tags":["work","go"]}`)
	if created.Code != 201 {
		t.Fatalf("创建任务: %d %s", created.Code, created.Body.String())
	}
	var task struct {
		ID   int64    `json:"id"`
		Tags []string `json:"tags"`
	}
	_ = json.Unmarshal(created.Body.Bytes(), &task)
	if task.ID != 1 || len(task.Tags) != 2 {
		t.Fatalf("created task = %+v", task)
	}
	if w := do(r, "GET", "/api/v1/tasks/1", token, ""); w.Code != 200 {
		t.Fatalf("详情: %d", w.Code)
	}
	if w := do(r, "GET", "/api/v1/tasks/999", token, ""); w.Code != 404 {
		t.Fatalf("不存在应 404, 得到 %d", w.Code)
	}

	// PATCH 部分更新 + 触发完成事件
	patched := do(r, "PATCH", "/api/v1/tasks/1", token, `{"status":"completed","tags":["work"]}`)
	if patched.Code != 200 || !strings.Contains(patched.Body.String(), `"completed"`) {
		t.Fatalf("PATCH: %d %s", patched.Code, patched.Body.String())
	}
	var patchedOut struct {
		Tags []string `json:"tags"`
	}
	_ = json.Unmarshal(patched.Body.Bytes(), &patchedOut)
	if len(patchedOut.Tags) != 1 || patchedOut.Tags[0] != "work" {
		t.Fatalf("标签更新异常: %+v, body=%s", patchedOut, patched.Body.String())
	}

	// 分页、状态与标签筛选
	list := do(r, "GET", "/api/v1/tasks?status=completed&tag=work&page=1&page_size=10", token, "")
	if list.Code != 200 || !strings.Contains(list.Body.String(), `"total":1`) {
		t.Fatalf("列表: %d %s", list.Code, list.Body.String())
	}
	if w := do(r, "GET", "/api/v1/tasks?tag=nonexistent", token, ""); !strings.Contains(w.Body.String(), `"total":0`) {
		t.Fatalf("标签筛选: %s", w.Body.String())
	}

	stats := do(r, "GET", "/api/v1/stats", token, "")
	if stats.Code != 200 || !strings.Contains(stats.Body.String(), `"completed_today":1`) {
		t.Fatalf("统计: %d %s", stats.Code, stats.Body.String())
	}

	// 用户隔离：第二个用户无法看到第一个用户的任务
	_ = do(r, "POST", "/api/v1/auth/register", "", `{"email":"b@b.com","name":"Bob","password":"123456"}`)
	lr2 := do(r, "POST", "/api/v1/auth/login", "", `{"email":"b@b.com","password":"123456"}`)
	var login2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(lr2.Body.Bytes(), &login2)
	if w := do(r, "GET", "/api/v1/tasks/1", login2.Token, ""); w.Code != 404 {
		t.Fatalf("跨用户访问应 404, 得到 %d", w.Code)
	}

	if w := do(r, "DELETE", "/api/v1/tasks/1", token, ""); w.Code != 204 {
		t.Fatalf("删除: %d", w.Code)
	}
	if w := do(r, "DELETE", "/api/v1/tasks/1", token, ""); w.Code != 404 {
		t.Fatalf("重复删除应 404, 得到 %d", w.Code)
	}
	if w := do(r, "GET", "/metrics", "", ""); w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("taskflow_http_requests_total")) {
		t.Fatalf("指标: %d", w.Code)
	}

	// 等待消费者处理完成事件
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > before+3 {
		t.Fatalf("goroutine 泄漏: 之前 %d, 之后 %d", before, after)
	}
}
