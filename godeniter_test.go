// Copyright (c) 2026 xbt. All rights reserved.
// Godeniter is licensed under the GNU General Public License v3.0 (GPL-3.0).
// See LICENSE file in the project root for full license information.

package godeniter

import (
	"encoding/json"
	"github.com/xbt/godeniter/router"
	"github.com/xbt/godeniter/session"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type AppConfig struct {
	Env string
}

func TestEngine_BasicAndDI(t *testing.T) {
	app := New()
	cfg := &AppConfig{Env: "production"}
	app.Map(cfg)

	// 1. 标准 Context Handler
	app.Get("/ping", func(c *Context) {
		c.JSON(http.StatusOK, H{"message": "pong"})
	})

	// 2. Martini 风格 Handler (参数依赖注入 + 返回值自动渲染)
	app.Get("/users/:id", func(params router.Params, config *AppConfig) (int, H) {
		return http.StatusOK, H{
			"user_id": params.Get("id"),
			"env":     config.Env,
		}
	})

	// 测试 /ping
	req := httptest.NewRequest("GET", "/ping", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("期望状态码 200，收到: %d", w.Code)
	}
	var res map[string]string
	json.Unmarshal(w.Body.Bytes(), &res)
	if res["message"] != "pong" {
		t.Errorf("响应内容不符合预期: %v", res)
	}

	// 测试 /users/:id 依赖注入
	req = httptest.NewRequest("GET", "/users/999", nil)
	w = httptest.NewRecorder()
	app.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("期望状态码 200，收到: %d", w.Code)
	}
	var userRes map[string]string
	json.Unmarshal(w.Body.Bytes(), &userRes)
	if userRes["user_id"] != "999" || userRes["env"] != "production" {
		t.Errorf("DI 返回值与参数不符合预期: %v", userRes)
	}
}

func TestEngine_MiddlewareOnion(t *testing.T) {
	app := New()
	calls := make([]string, 0)

	// 中间件 1
	app.Use(func(c *Context) {
		calls = append(calls, "mw1_start")
		c.Next()
		calls = append(calls, "mw1_end")
	})

	// 中间件 2
	app.Use(func(c *Context) {
		calls = append(calls, "mw2_start")
		c.Next()
		calls = append(calls, "mw2_end")
	})

	app.Get("/test", func(c *Context) {
		calls = append(calls, "handler")
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	expectedCalls := []string{"mw1_start", "mw2_start", "handler", "mw2_end", "mw1_end"}
	if len(calls) != len(expectedCalls) {
		t.Fatalf("中间件执行链路长度不匹配: %v", calls)
	}
	for i, name := range expectedCalls {
		if calls[i] != name {
			t.Errorf("中间件执行顺序错误，期望 [%s]，实际 [%s]", name, calls[i])
		}
	}
}

func TestEngine_Recovery(t *testing.T) {
	app := New()
	app.Use(Recovery())

	app.Get("/panic", func(c *Context) {
		panic("something went wrong!")
	})

	req := httptest.NewRequest("GET", "/panic", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Recovery 中间件未正确返回 500 状态码，收到: %d", w.Code)
	}
}

func TestEngine_GroupAndPost(t *testing.T) {
	app := New()
	api := app.Group("/api/v1")

	type LoginPayload struct {
		Username string `json:"username"`
	}

	api.Post("/login", func(c *Context) {
		var p LoginPayload
		if err := c.BindJSON(&p); err != nil {
			c.String(http.StatusBadRequest, "invalid json")
			return
		}
		c.JSON(http.StatusOK, H{"token": "token_for_" + p.Username})
	})

	body := strings.NewReader(`{"username": "ben"}`)
	req := httptest.NewRequest("POST", "/api/v1/login", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("POST 绑定响应状态码错误: %d", w.Code)
	}
	var res map[string]string
	json.Unmarshal(w.Body.Bytes(), &res)
	if res["token"] != "token_for_ben" {
		t.Errorf("Token 返回值不符合预期: %v", res)
	}
}

func TestEngine_RedirectAndSession(t *testing.T) {
	app := Classic()
	store := session.NewCookieStore("my-secret-key-123456")
	app.Use(Session(store, "test_session"))

	app.Post("/login", func(c *Context, sess session.Session) {
		sess.Set("username", "admin")
		sess.SetFlash("notice", "login successful")
		c.Redirect(http.StatusFound, "/dashboard")
	})

	req := httptest.NewRequest("POST", "/login", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusFound {
		t.Fatalf("Expected 302 redirect, got %d", res.StatusCode)
	}
	if res.Header.Get("Location") != "/dashboard" {
		t.Fatalf("Expected Location: /dashboard, got %s", res.Header.Get("Location"))
	}
	cookie := res.Header.Get("Set-Cookie")
	if !strings.Contains(cookie, "test_session=") {
		t.Fatalf("Expected Set-Cookie header containing test_session, got: %s", cookie)
	}
}

func TestPreprocessHTMLTemplate(t *testing.T) {
	rawHTML := `
<!-- 这是普通HTML注释，应完整保留 -->
<div class="box">
    <!--{{ if .CurrentUser }}-->
        <span>欢迎，<!--{{ .CurrentUser }}-->！</span>
    <!--{{ else }}-->
        <a href="/login">请登录</a>
    <!--{{ end }}-->
</div>
`
	processed := PreprocessHTMLTemplate(rawHTML)

	// 1. 验证普通注释完整保留
	if !strings.Contains(processed, "<!-- 这是普通HTML注释，应完整保留 -->") {
		t.Errorf("普通注释应完整保留")
	}

	// 2. 验证 <!--{{ ... }}--> 成功解构为 {{ ... }}
	if !strings.Contains(processed, "{{ if .CurrentUser }}") {
		t.Errorf("预期生成 {{ if .CurrentUser }}")
	}
	if !strings.Contains(processed, "{{ .CurrentUser }}") {
		t.Errorf("预期生成 {{ .CurrentUser }}")
	}
	if !strings.Contains(processed, "{{ end }}") {
		t.Errorf("预期生成 {{ end }}")
	}
	if strings.Contains(processed, "<!--{{") || strings.Contains(processed, "}}-->") {
		t.Errorf("不应残留任何 <!--{{ 或 }}--> 标记")
	}
}

func TestPrintBanner(t *testing.T) {
	// 验证 PrintBanner 正常运行且不 panic
	PrintBanner(":8080")
	PrintBanner("127.0.0.1:9000")
}
