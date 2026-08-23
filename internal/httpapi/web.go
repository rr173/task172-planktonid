// Package httpapi 的 web 资源挂载：提供可访问的浮游生物鉴定证据复核页。
// 页面通过同源 /api 接口加载样本、特征、候选证据与复核结果，不使用模拟数据。
package httpapi

import (
	"embed"
	"net/http"
)

//go:embed web/index.html web/workspace.js
var workspaceAssets embed.FS

// handleWorkspace 返回鉴定复核工作台页面。
func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	serveAsset(w, "web/index.html", "text/html; charset=utf-8")
}

// handleWorkspaceScript 返回工作台脚本。
func (s *Server) handleWorkspaceScript(w http.ResponseWriter, r *http.Request) {
	serveAsset(w, "web/workspace.js", "application/javascript; charset=utf-8")
}

// serveAsset 从嵌入文件系统读取资源并写出。
func serveAsset(w http.ResponseWriter, name, contentType string) {
	b, err := workspaceAssets.ReadFile(name)
	if err != nil {
		http.Error(w, "workspace asset unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(b)
}
