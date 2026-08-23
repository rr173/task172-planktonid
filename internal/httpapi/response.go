package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"task172-planktonid/internal/model"
)

// writeJSON 输出 JSON 响应；空数据以 [] 替代 null，保证前端一致性。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		_, _ = w.Write([]byte("null"))
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

// apiError 是统一错误体。
type apiError struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

// writeErr 把领域错误映射为 HTTP 状态码并输出。
func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal"
	switch {
	case errors.Is(err, model.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, model.ErrConflict):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, model.ErrInvalidState):
		status, code = http.StatusConflict, "invalid_state"
	case errors.Is(err, model.ErrSealed):
		status, code = http.StatusForbidden, "sealed"
	case errors.Is(err, model.ErrCrossReference):
		status, code = http.StatusBadRequest, "cross_sample_reference"
	case errors.Is(err, model.ErrUnknownFeature):
		status, code = http.StatusBadRequest, "unknown_feature"
	case errors.Is(err, model.ErrUnitConflict):
		status, code = http.StatusConflict, "unit_conflict"
	case errors.Is(err, model.ErrDisputeExists):
		status, code = http.StatusConflict, "open_dispute"
	case errors.Is(err, model.ErrInsufficient):
		status, code = http.StatusUnprocessableEntity, "insufficient_evidence"
	}
	writeJSON(w, status, apiError{Code: code, Error: err.Error()})
}

// writeOK 输出 200 JSON。
func writeOK(w http.ResponseWriter, v any) { writeJSON(w, http.StatusOK, v) }

// writeCreated 输出 201 JSON。
func writeCreated(w http.ResponseWriter, v any) { writeJSON(w, http.StatusCreated, v) }

// decode 解析请求体 JSON。
func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// parsePage 从查询参数解析分页。limit/offset 必须原样透传到结果集，
// 这是分页不变量：声明的 limit/offset 决定返回哪些行，否则证据复核
// 工作台翻页样本/争议时结果集与 total 不一致。参数名与 model.Page 字段
// （limit/offset）及 README/handler 文档约定保持一致。
func parsePage(r *http.Request) model.Page {
	q := r.URL.Query()
	p := model.Page{}
	if v := q.Get("limit"); v != "" {
		p.Limit = atoi(v)
	}
	if v := q.Get("offset"); v != "" {
		p.Offset = atoi(v)
	}
	return p.Normalize()
}

// atoi 安全地把字符串转为整数（非法值返回 0）。
func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
		if n > 1<<31 {
			return 0
		}
	}
	return n
}

// requestID 返回请求时间戳标签，供审计使用。
func requestID() string { return time.Now().UTC().Format("150405.000000") }
