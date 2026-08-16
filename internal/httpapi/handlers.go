package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"microfilm-copy-service/internal/domain"
	"microfilm-copy-service/internal/service"
)

// Handler 持有服务层引用
type Handler struct {
	svc *service.CopyService
}

func NewHandler(svc *service.CopyService) *Handler {
	return &Handler{svc: svc}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, v interface{}) error {
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(v)
}

// CreateFilmRoll 处理 POST /api/v1/film-rolls
func (h *Handler) CreateFilmRoll(w http.ResponseWriter, r *http.Request) {
	var roll domain.FilmRoll
	if err := decodeJSON(r, &roll); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.svc.CreateFilmRoll(roll); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, roll)
}

// GetFilmRoll 处理 GET /api/v1/film-rolls/{id}
func (h *Handler) GetFilmRoll(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/film-rolls/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少胶片卷ID")
		return
	}
	roll, err := h.svc.GetFilmRoll(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, roll)
}

// CreateCopyRequest 处理 POST /api/v1/copy-requests
func (h *Handler) CreateCopyRequest(w http.ResponseWriter, r *http.Request) {
	var req domain.CopyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.svc.CreateCopyRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// 重新获取以包含服务端设置的字段
	created, _ := h.svc.GetCopyRequest(req.ID)
	writeJSON(w, http.StatusCreated, created)
}

// ListCopyRequests 处理 GET /api/v1/copy-requests?applicant=xxx&unpicked=true
func (h *Handler) ListCopyRequests(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	applicant := query.Get("applicant")
	unpicked := query.Get("unpicked") == "true"

	var result []domain.CopyRequest
	if applicant != "" && unpicked {
		result = h.svc.ListUnpickedByApplicant(applicant)
	} else if applicant != "" {
		result = h.svc.ListCopyRequests(func(req domain.CopyRequest) bool {
			return req.Applicant == applicant
		})
	} else {
		result = h.svc.ListCopyRequests(nil)
	}
	writeJSON(w, http.StatusOK, result)
}

// ApproveRequest 处理 POST /api/v1/copy-requests/{id}/approve
func (h *Handler) ApproveRequest(w http.ResponseWriter, r *http.Request) {
	id := extractID(r.URL.Path, "/approve")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少申请ID")
		return
	}
	var body struct {
		ApprovedQuantity int    `json:"approved_quantity"`
		AuditNote        string `json:"audit_note"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.svc.ApproveRequest(id, body.ApprovedQuantity, body.AuditNote); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, _ := h.svc.GetCopyRequest(id)
	writeJSON(w, http.StatusOK, updated)
}

// RejectRequest 处理 POST /api/v1/copy-requests/{id}/reject
func (h *Handler) RejectRequest(w http.ResponseWriter, r *http.Request) {
	id := extractID(r.URL.Path, "/reject")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少申请ID")
		return
	}
	var body struct {
		AuditNote string `json:"audit_note"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.svc.RejectRequest(id, body.AuditNote); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, _ := h.svc.GetCopyRequest(id)
	writeJSON(w, http.StatusOK, updated)
}

// ProduceRequest 处理 POST /api/v1/copy-requests/{id}/production
func (h *Handler) ProduceRequest(w http.ResponseWriter, r *http.Request) {
	id := extractID(r.URL.Path, "/production")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少申请ID")
		return
	}
	var body struct {
		ProducedQuantity int `json:"produced_quantity"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.svc.ProduceRequest(id, body.ProducedQuantity); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, _ := h.svc.GetCopyRequest(id)
	writeJSON(w, http.StatusOK, updated)
}

// PickupRequest 处理 POST /api/v1/copy-requests/{id}/pickup
func (h *Handler) PickupRequest(w http.ResponseWriter, r *http.Request) {
	id := extractID(r.URL.Path, "/pickup")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少申请ID")
		return
	}
	if err := h.svc.PickupRequest(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, _ := h.svc.GetCopyRequest(id)
	writeJSON(w, http.StatusOK, updated)
}

// extractID 从形如 /api/v1/copy-requests/{id}/action 的路径中提取 id
func extractID(path, action string) string {
	prefix := "/api/v1/copy-requests/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(path, prefix)
	if !strings.HasSuffix(rest, action) {
		return ""
	}
	id := strings.TrimSuffix(rest, action)
	if id == "" || strings.Contains(id, "/") {
		return ""
	}
	return id
}
