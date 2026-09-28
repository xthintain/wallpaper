package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wallpaper/internal/config"
	"wallpaper/internal/logx"
	"wallpaper/internal/respond"
)

func testApp(t *testing.T, limit int) (*App, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	logCfg := config.LogConfig{Level: "debug", Format: "json"}
	logger := logx.NewWriter(&buf, logCfg)
	cfg := config.Config{
		Listen:             "127.0.0.1:0",
		DataDir:            t.TempDir(),
		Timezone:           "Asia/Shanghai",
		RateLimitPerMinute: limit,
		AllowedOrigins:     []string{"http://player.local"},
		Auth:               config.AuthConfig{APIKey: "test-key-123"},
		Log:                logCfg,
	}
	application, err := New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Close)
	return application, &buf
}

func TestHealthAndReady(t *testing.T) {
	application, buf := testApp(t, 0)
	srv := httptest.NewServer(application.Handler())
	t.Cleanup(srv.Close)

	res, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("health status %d", res.StatusCode)
	}
	requestID := res.Header.Get("X-Request-Id")
	if len(requestID) < 8 {
		t.Fatalf("缺少 request id: %q", requestID)
	}
	ready, err := http.Get(srv.URL + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	defer ready.Body.Close()
	if ready.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(ready.Body)
		t.Fatalf("ready status %d body %s", ready.StatusCode, body)
	}
	if !strings.Contains(buf.String(), requestID) {
		t.Fatalf("入口日志没有串上 requestId: %s", buf.String())
	}
}

func TestAuthAndStub(t *testing.T) {
	application, _ := testApp(t, 0)
	srv := httptest.NewServer(application.Handler())
	t.Cleanup(srv.Close)

	res, err := http.Get(srv.URL + "/wallpapers")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", res.StatusCode)
	}
	var body respond.ErrorBody
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "unauthorized" || body.Details == nil {
		t.Fatalf("错误体不符: %+v", body)
	}

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/wallpapers", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer test-key-123")
	okRes, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer okRes.Body.Close()
	if okRes.StatusCode != http.StatusNotImplemented {
		t.Fatalf("status %d", okRes.StatusCode)
	}
}

func TestCORSRejectsUnknownOrigin(t *testing.T) {
	application, _ := testApp(t, 0)
	srv := httptest.NewServer(application.Handler())
	t.Cleanup(srv.Close)

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://evil.example")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d", res.StatusCode)
	}
}

func TestRateLimit(t *testing.T) {
	application, _ := testApp(t, 1)
	srv := httptest.NewServer(application.Handler())
	t.Cleanup(srv.Close)

	first, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	first.Body.Close()
	second, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Body.Close()
	if second.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status %d", second.StatusCode)
	}
}

func TestSSELogChain(t *testing.T) {
	application, buf := testApp(t, 0)
	srv := httptest.NewServer(application.Handler())
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer test-key-123")
	req.Header.Set("X-Request-Id", "sse-test-01")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("status %d body %s", res.StatusCode, body)
	}
	reader := bufio.NewReader(res.Body)
	var chunk strings.Builder
	for {
		line, err := reader.ReadString('\n')
		chunk.WriteString(line)
		if strings.Contains(chunk.String(), "sse-test-01") && strings.HasSuffix(chunk.String(), "\n\n") {
			break
		}
		if err != nil {
			t.Fatalf("读取 SSE 失败: %v payload %s", err, chunk.String())
		}
	}
	cancel()
	_, _ = io.Copy(io.Discard, res.Body)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && !strings.Contains(buf.String(), "请求完成") {
		time.Sleep(10 * time.Millisecond)
	}

	logs := buf.String()
	for _, want := range []string{"sse-test-01", "鉴权通过", "sse 已连接", "sse 已发送", "sse 已断开", "请求完成"} {
		if !strings.Contains(logs, want) {
			t.Fatalf("日志缺少 %q\n%s", want, logs)
		}
	}
	if !strings.Contains(logs, `"module":"notify"`) || !strings.Contains(logs, `"timestamp"`) {
		t.Fatalf("日志字段不完整\n%s", logs)
	}
}
