package domain

import "time"

// FilmRoll 表示一卷微缩胶片
type FilmRoll struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Restricted   bool          `json:"restricted"`
	TotalPages   int           `json:"total_pages"`
	PageSegments []PageSegment `json:"page_segments,omitempty"`
}

// PageSegment 表示胶片卷中预定义的页段
type PageSegment struct {
	ID        string `json:"id"`
	StartPage int    `json:"start_page"`
	EndPage   int    `json:"end_page"`
}

// RequestedSegment 表示申请中请求复制的页段
type RequestedSegment struct {
	SegmentID string `json:"segment_id,omitempty"`
	StartPage int    `json:"start_page"`
	EndPage   int    `json:"end_page"`
	Quantity  int    `json:"quantity"`
}

// CopyRequest 表示一个复制申请
type CopyRequest struct {
	ID                string             `json:"id"`
	FilmRollID        string             `json:"film_roll_id"`
	Applicant         string             `json:"applicant"`
	Status            string             `json:"status"`
	RequestedSegments []RequestedSegment `json:"requested_segments"`
	ApprovedQuantity  int                `json:"approved_quantity"`
	ProducedQuantity  int                `json:"produced_quantity"`
	AuditNote         string             `json:"audit_note,omitempty"`
	PickedUp          bool               `json:"picked_up"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
	PickedUpAt        *time.Time         `json:"picked_up_at,omitempty"`
}

// 申请状态常量
const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusCompleted = "completed"
	StatusPickedUp  = "picked_up"
)

// TotalRequestedQuantity 计算申请请求的总数量
func TotalRequestedQuantity(req CopyRequest) int {
	total := 0
	for _, seg := range req.RequestedSegments {
		total += seg.Quantity
	}
	return total
}
