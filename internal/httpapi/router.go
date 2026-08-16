package httpapi

import (
	"net/http"
	"strings"
)

// ServeHTTP 实现 http.Handler 接口，进行路由分发
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case path == "/api/v1/film-rolls" && r.Method == http.MethodPost:
		h.CreateFilmRoll(w, r)
	case strings.HasPrefix(path, "/api/v1/film-rolls/") && r.Method == http.MethodGet:
		h.GetFilmRoll(w, r)
	case path == "/api/v1/copy-requests" && r.Method == http.MethodPost:
		h.CreateCopyRequest(w, r)
	case path == "/api/v1/copy-requests" && r.Method == http.MethodGet:
		h.ListCopyRequests(w, r)
	case strings.HasSuffix(path, "/approve") && r.Method == http.MethodPost:
		h.ApproveRequest(w, r)
	case strings.HasSuffix(path, "/reject") && r.Method == http.MethodPost:
		h.RejectRequest(w, r)
	case strings.HasSuffix(path, "/production") && r.Method == http.MethodPost:
		h.ProduceRequest(w, r)
	case strings.HasSuffix(path, "/pickup") && r.Method == http.MethodPost:
		h.PickupRequest(w, r)
	default:
		writeError(w, http.StatusNotFound, "接口不存在")
	}
}
