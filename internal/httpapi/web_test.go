package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"task172-planktonid/internal/service"
	"task172-planktonid/internal/store"
)

// newTestServer 打开临时数据库并构建完整 HTTP 服务。
func newTestServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "api.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewServer(service.New(st))
}

// TestWorkspacePageAndAssets 验证根路径工作台页面与静态资源可访问。
func TestWorkspacePageAndAssets(t *testing.T) {
	srv := newTestServer(t)
	for _, tc := range []struct {
		path     string
		contains string
	}{
		{"/", "浮游生物形态鉴定证据复核台"},
		{"/workspace.js", "refreshSpecimens"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", tc.path, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), tc.contains) {
			t.Fatalf("GET %s did not contain %q", tc.path, tc.contains)
		}
	}
}

// TestStatsEndpoint 验证 /api/stats 可用。
func TestStatsEndpoint(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats: %d %s", rec.Code, rec.Body.String())
	}
}
