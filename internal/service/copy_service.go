package service

import (
	"errors"
	"time"

	"microfilm-copy-service/internal/domain"
	"microfilm-copy-service/internal/store"
)

var (
	ErrFilmRollNotFound                 = store.ErrFilmRollNotFound
	ErrCopyRequestNotFound              = store.ErrCopyRequestNotFound
	ErrInvalidPageRange                 = errors.New("页段范围无效：必须在胶片卷页数范围内且起始页不大于结束页")
	ErrSegmentNotFound                  = errors.New("指定的页段不存在于该胶片卷")
	ErrInvalidStatus                    = errors.New("当前状态不允许该操作")
	ErrInvalidApprovedQuantity          = errors.New("批准数量必须大于0且不超过申请总数量")
	ErrRestrictedRequiresNote           = errors.New("受限胶片卷批准时必须填写审核备注")
	ErrProducedQuantityExceedsApproved  = errors.New("制作数量不能超过批准数量")
	ErrAlreadyPickedUp                  = errors.New("该申请已领取，不能重复领取")
	ErrNotCompleted                     = errors.New("申请尚未制作完成，不能领取")
	ErrFilmRollTotalPagesInvalid        = errors.New("总页数必须大于0")
	ErrRequestQuantityInvalid           = errors.New("申请数量必须大于0")
	ErrProductionQuantityInvalid        = errors.New("制作数量必须大于0")
)

type CopyService struct {
	store *store.MemoryStore
}

func NewCopyService(s *store.MemoryStore) *CopyService {
	return &CopyService{store: s}
}

// CreateFilmRoll 登记胶片卷
func (s *CopyService) CreateFilmRoll(roll domain.FilmRoll) error {
	if roll.TotalPages <= 0 {
		return ErrFilmRollTotalPagesInvalid
	}
	for _, seg := range roll.PageSegments {
		if seg.StartPage < 1 || seg.EndPage > roll.TotalPages || seg.StartPage > seg.EndPage {
			return ErrInvalidPageRange
		}
	}
	return s.store.CreateFilmRoll(roll)
}

// GetFilmRoll 获取胶片卷
func (s *CopyService) GetFilmRoll(id string) (domain.FilmRoll, error) {
	return s.store.GetFilmRoll(id)
}

// CreateCopyRequest 创建复制申请
func (s *CopyService) CreateCopyRequest(req domain.CopyRequest) error {
	roll, err := s.store.GetFilmRoll(req.FilmRollID)
	if err != nil {
		return err
	}

	for i := range req.RequestedSegments {
		seg := &req.RequestedSegments[i]
		if seg.Quantity <= 0 {
			return ErrRequestQuantityInvalid
		}
		if seg.SegmentID != "" {
			found := false
			for _, ps := range roll.PageSegments {
				if ps.ID == seg.SegmentID {
					seg.StartPage = ps.StartPage
					seg.EndPage = ps.EndPage
					found = true
					break
				}
			}
			if !found {
				return ErrSegmentNotFound
			}
		}
		if seg.StartPage < 1 || seg.EndPage > roll.TotalPages || seg.StartPage > seg.EndPage {
			return ErrInvalidPageRange
		}
	}

	now := time.Now()
	req.Status = domain.StatusPending
	req.CreatedAt = now
	req.UpdatedAt = now
	req.PickedUp = false
	req.PickedUpAt = nil
	return s.store.CreateCopyRequest(req)
}

// GetCopyRequest 获取复制申请
func (s *CopyService) GetCopyRequest(id string) (domain.CopyRequest, error) {
	return s.store.GetCopyRequest(id)
}

// ApproveRequest 批准申请
func (s *CopyService) ApproveRequest(id string, approvedQuantity int, auditNote string) error {
	req, err := s.store.GetCopyRequest(id)
	if err != nil {
		return err
	}
	if req.Status != domain.StatusPending {
		return ErrInvalidStatus
	}
	roll, err := s.store.GetFilmRoll(req.FilmRollID)
	if err != nil {
		return err
	}
	if roll.Restricted && auditNote == "" {
		return ErrRestrictedRequiresNote
	}
	totalQty := domain.TotalRequestedQuantity(req)
	if approvedQuantity <= 0 || approvedQuantity > totalQty {
		return ErrInvalidApprovedQuantity
	}
	req.Status = domain.StatusApproved
	req.ApprovedQuantity = approvedQuantity
	req.AuditNote = auditNote
	req.UpdatedAt = time.Now()
	return s.store.UpdateCopyRequest(req)
}

// RejectRequest 驳回申请
func (s *CopyService) RejectRequest(id string, auditNote string) error {
	req, err := s.store.GetCopyRequest(id)
	if err != nil {
		return err
	}
	if req.Status != domain.StatusPending {
		return ErrInvalidStatus
	}
	req.Status = domain.StatusRejected
	req.AuditNote = auditNote
	req.UpdatedAt = time.Now()
	return s.store.UpdateCopyRequest(req)
}

// ProduceRequest 制作复制件，支持分批累计
func (s *CopyService) ProduceRequest(id string, producedQuantity int) error {
	if producedQuantity <= 0 {
		return ErrProductionQuantityInvalid
	}
	req, err := s.store.GetCopyRequest(id)
	if err != nil {
		return err
	}
	if req.Status != domain.StatusApproved {
		return ErrInvalidStatus
	}
	newTotal := req.ProducedQuantity + producedQuantity
	if producedQuantity > req.ApprovedQuantity {
		return ErrProducedQuantityExceedsApproved
	}
	req.ProducedQuantity = newTotal
	if newTotal == req.ApprovedQuantity {
		req.Status = domain.StatusCompleted
	}
	req.UpdatedAt = time.Now()
	return s.store.UpdateCopyRequest(req)
}

// PickupRequest 领取复制件
func (s *CopyService) PickupRequest(id string) error {
	req, err := s.store.GetCopyRequest(id)
	if err != nil {
		return err
	}
	if req.PickedUp {
		return ErrAlreadyPickedUp
	}
	if req.Status != domain.StatusCompleted {
		return ErrNotCompleted
	}
	req.PickedUp = true
	req.Status = domain.StatusPickedUp
	now := time.Now()
	req.PickedUpAt = &now
	req.UpdatedAt = now
	return s.store.UpdateCopyRequest(req)
}

// ListUnpickedByApplicant 查询某申请人所有未领取的复制件
func (s *CopyService) ListUnpickedByApplicant(applicant string) []domain.CopyRequest {
	return s.store.ListCopyRequests(func(req domain.CopyRequest) bool {
		return req.Applicant == applicant && !req.PickedUp
	})
}

// ListCopyRequests 列出所有复制申请，可按条件和过滤器
func (s *CopyService) ListCopyRequests(filter func(domain.CopyRequest) bool) []domain.CopyRequest {
	return s.store.ListCopyRequests(filter)
}
