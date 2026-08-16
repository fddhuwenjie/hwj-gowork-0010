package service

import (
	"testing"

	"microfilm-copy-service/internal/domain"
	"microfilm-copy-service/internal/store"
)

func setupService() *CopyService {
	memStore := store.NewMemoryStore()
	svc := NewCopyService(memStore)
	// 创建一个普通卷
	roll := domain.FilmRoll{
		ID:         "roll-001",
		Title:      "测试卷",
		Restricted: false,
		TotalPages: 100,
		PageSegments: []domain.PageSegment{
			{ID: "seg-1", StartPage: 1, EndPage: 20},
			{ID: "seg-2", StartPage: 21, EndPage: 50},
		},
	}
	_ = svc.CreateFilmRoll(roll)
	// 创建一个受限卷
	restrictedRoll := domain.FilmRoll{
		ID:         "roll-restricted",
		Title:      "受限卷",
		Restricted: true,
		TotalPages: 80,
	}
	_ = svc.CreateFilmRoll(restrictedRoll)
	return svc
}

func TestCreateCopyRequestPageRange(t *testing.T) {
	svc := setupService()

	tests := []struct {
		name        string
		segments    []domain.RequestedSegment
		expectError bool
	}{
		{
			name: "有效范围",
			segments: []domain.RequestedSegment{
				{StartPage: 1, EndPage: 10, Quantity: 2},
			},
			expectError: false,
		},
		{
			name: "起始页小于1",
			segments: []domain.RequestedSegment{
				{StartPage: 0, EndPage: 10, Quantity: 1},
			},
			expectError: true,
		},
		{
			name: "结束页超出总页数",
			segments: []domain.RequestedSegment{
				{StartPage: 90, EndPage: 101, Quantity: 1},
			},
			expectError: true,
		},
		{
			name: "起始页大于结束页",
			segments: []domain.RequestedSegment{
				{StartPage: 20, EndPage: 10, Quantity: 1},
			},
			expectError: true,
		},
		{
			name: "使用预定义段",
			segments: []domain.RequestedSegment{
				{SegmentID: "seg-1", Quantity: 3},
			},
			expectError: false,
		},
		{
			name: "预定义段不存在",
			segments: []domain.RequestedSegment{
				{SegmentID: "seg-nonexist", Quantity: 1},
			},
			expectError: true,
		},
		{
			name: "数量为0",
			segments: []domain.RequestedSegment{
				{StartPage: 1, EndPage: 10, Quantity: 0},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := domain.CopyRequest{
				ID:                "req-" + tt.name,
				FilmRollID:        "roll-001",
				Applicant:         "张三",
				RequestedSegments: tt.segments,
			}
			err := svc.CreateCopyRequest(req)
			if tt.expectError && err == nil {
				t.Errorf("期望错误但未返回")
			}
			if !tt.expectError && err != nil {
				t.Errorf("不期望错误但返回: %v", err)
			}
		})
	}
}

func TestAuditStatusFlow(t *testing.T) {
	svc := setupService()
	req := domain.CopyRequest{
		ID:         "req-audit",
		FilmRollID: "roll-001",
		Applicant:  "李四",
		RequestedSegments: []domain.RequestedSegment{
			{StartPage: 1, EndPage: 10, Quantity: 5},
		},
	}
	if err := svc.CreateCopyRequest(req); err != nil {
		t.Fatalf("创建申请失败: %v", err)
	}

	// 批准成功
	if err := svc.ApproveRequest("req-audit", 5, ""); err != nil {
		t.Fatalf("首次批准失败: %v", err)
	}
	// 再次批准应失败
	if err := svc.ApproveRequest("req-audit", 5, ""); err == nil {
		t.Errorf("已批准后再次批准应失败")
	}
	// 已批准后驳回应失败
	if err := svc.RejectRequest("req-audit", ""); err == nil {
		t.Errorf("已批准后驳回应失败")
	}

	// 新建一个申请测试驳回
	req2 := domain.CopyRequest{
		ID:         "req-reject",
		FilmRollID: "roll-001",
		Applicant:  "王五",
		RequestedSegments: []domain.RequestedSegment{
			{StartPage: 11, EndPage: 20, Quantity: 3},
		},
	}
	if err := svc.CreateCopyRequest(req2); err != nil {
		t.Fatalf("创建申请失败: %v", err)
	}
	if err := svc.RejectRequest("req-reject", "不符合要求"); err != nil {
		t.Fatalf("驳回失败: %v", err)
	}
	// 驳回后批准应失败
	if err := svc.ApproveRequest("req-reject", 3, ""); err == nil {
		t.Errorf("已驳回后批准应失败")
	}
}

func TestRestrictedApprovalRequiresNote(t *testing.T) {
	svc := setupService()
	req := domain.CopyRequest{
		ID:         "req-restricted",
		FilmRollID: "roll-restricted",
		Applicant:  "赵六",
		RequestedSegments: []domain.RequestedSegment{
			{StartPage: 1, EndPage: 10, Quantity: 2},
		},
	}
	if err := svc.CreateCopyRequest(req); err != nil {
		t.Fatalf("创建申请失败: %v", err)
	}

	// 无备注批准应失败
	if err := svc.ApproveRequest("req-restricted", 2, ""); err == nil {
		t.Errorf("受限卷无备注批准应失败")
	}
	// 有备注批准应成功
	if err := svc.ApproveRequest("req-restricted", 2, "已审核，同意复制"); err != nil {
		t.Fatalf("受限卷有备注批准失败: %v", err)
	}
}

func TestBatchProduction(t *testing.T) {
	svc := setupService()
	req := domain.CopyRequest{
		ID:         "req-batch",
		FilmRollID: "roll-001",
		Applicant:  "孙七",
		RequestedSegments: []domain.RequestedSegment{
			{StartPage: 1, EndPage: 10, Quantity: 10},
		},
	}
	if err := svc.CreateCopyRequest(req); err != nil {
		t.Fatalf("创建申请失败: %v", err)
	}
	if err := svc.ApproveRequest("req-batch", 10, ""); err != nil {
		t.Fatalf("批准失败: %v", err)
	}

	// 第一批生产4
	if err := svc.ProduceRequest("req-batch", 4); err != nil {
		t.Fatalf("第一批生产失败: %v", err)
	}
	// 尝试生产7超过批准数量应失败
	if err := svc.ProduceRequest("req-batch", 7); err == nil {
		t.Errorf("超过批准数量应失败")
	}
	// 第二批生产6，累计10，完成
	if err := svc.ProduceRequest("req-batch", 6); err != nil {
		t.Fatalf("第二批生产失败: %v", err)
	}
	// 检查状态已变为 completed
	updated, _ := svc.store.GetCopyRequest("req-batch")
	if updated.Status != domain.StatusCompleted {
		t.Errorf("期望状态 implemented, 实际 %s", updated.Status)
	}
	// 完成后再生产应失败
	if err := svc.ProduceRequest("req-batch", 1); err == nil {
		t.Errorf("已完成后再生产应失败")
	}
}

func TestRepeatedPickup(t *testing.T) {
	svc := setupService()
	req := domain.CopyRequest{
		ID:         "req-pickup",
		FilmRollID: "roll-001",
		Applicant:  "周八",
		RequestedSegments: []domain.RequestedSegment{
			{StartPage: 1, EndPage: 5, Quantity: 2},
		},
	}
	if err := svc.CreateCopyRequest(req); err != nil {
		t.Fatalf("创建申请失败: %v", err)
	}
	if err := svc.ApproveRequest("req-pickup", 2, ""); err != nil {
		t.Fatalf("批准失败: %v", err)
	}
	if err := svc.ProduceRequest("req-pickup", 2); err != nil {
		t.Fatalf("生产失败: %v", err)
	}
	// 第一次领取成功
	if err := svc.PickupRequest("req-pickup"); err != nil {
		t.Fatalf("第一次领取失败: %v", err)
	}
	// 第二次领取失败
	if err := svc.PickupRequest("req-pickup"); err == nil {
		t.Errorf("重复领取应失败")
	}
}

func TestListUnpickedByApplicantExcludesPickedUpRequests(t *testing.T) {
	svc := setupService()
	requests := []domain.CopyRequest{
		{
			ID:         "req-unpicked",
			FilmRollID: "roll-001",
			Applicant:  "同一申请人",
			RequestedSegments: []domain.RequestedSegment{
				{StartPage: 1, EndPage: 5, Quantity: 1},
			},
		},
		{
			ID:         "req-picked-up",
			FilmRollID: "roll-001",
			Applicant:  "同一申请人",
			RequestedSegments: []domain.RequestedSegment{
				{StartPage: 6, EndPage: 10, Quantity: 1},
			},
		},
	}
	for _, req := range requests {
		if err := svc.CreateCopyRequest(req); err != nil {
			t.Fatalf("创建申请 %s 失败: %v", req.ID, err)
		}
		if err := svc.ApproveRequest(req.ID, 1, ""); err != nil {
			t.Fatalf("批准申请 %s 失败: %v", req.ID, err)
		}
		if err := svc.ProduceRequest(req.ID, 1); err != nil {
			t.Fatalf("完成申请 %s 失败: %v", req.ID, err)
		}
	}
	if err := svc.PickupRequest("req-picked-up"); err != nil {
		t.Fatalf("领取复制件失败: %v", err)
	}

	got := svc.ListUnpickedByApplicant("同一申请人")
	if len(got) != 1 || got[0].ID != "req-unpicked" {
		t.Fatalf("未领取列表应只包含 req-unpicked，实际为 %+v", got)
	}
}

func TestListUnpickedByApplicantIsolatesApplicants(t *testing.T) {
	svc := setupService()
	requests := []domain.CopyRequest{
		{
			ID:         "req-a-unpicked",
			FilmRollID: "roll-001",
			Applicant:  "申请人甲",
			RequestedSegments: []domain.RequestedSegment{
				{StartPage: 1, EndPage: 5, Quantity: 1},
			},
		},
		{
			ID:         "req-a-picked-up",
			FilmRollID: "roll-001",
			Applicant:  "申请人甲",
			RequestedSegments: []domain.RequestedSegment{
				{StartPage: 6, EndPage: 10, Quantity: 1},
			},
		},
		{
			ID:         "req-b-unpicked",
			FilmRollID: "roll-001",
			Applicant:  "申请人乙",
			RequestedSegments: []domain.RequestedSegment{
				{StartPage: 11, EndPage: 15, Quantity: 1},
			},
		},
		{
			ID:         "req-b-picked-up",
			FilmRollID: "roll-001",
			Applicant:  "申请人乙",
			RequestedSegments: []domain.RequestedSegment{
				{StartPage: 16, EndPage: 20, Quantity: 1},
			},
		},
	}
	for _, req := range requests {
		if err := svc.CreateCopyRequest(req); err != nil {
			t.Fatalf("创建申请 %s 失败: %v", req.ID, err)
		}
		if err := svc.ApproveRequest(req.ID, 1, ""); err != nil {
			t.Fatalf("批准申请 %s 失败: %v", req.ID, err)
		}
		if err := svc.ProduceRequest(req.ID, 1); err != nil {
			t.Fatalf("完成申请 %s 失败: %v", req.ID, err)
		}
	}
	if err := svc.PickupRequest("req-a-picked-up"); err != nil {
		t.Fatalf("领取申请人甲的复制件失败: %v", err)
	}
	if err := svc.PickupRequest("req-b-picked-up"); err != nil {
		t.Fatalf("领取申请人乙的复制件失败: %v", err)
	}

	// 查询申请人甲的未领取记录，不应混入甲已领取的记录，也不应混入乙的任何记录
	got := svc.ListUnpickedByApplicant("申请人甲")
	if len(got) != 1 || got[0].ID != "req-a-unpicked" {
		t.Fatalf("申请人甲的未领取列表应只包含 req-a-unpicked，实际为 %+v", got)
	}
	for _, r := range got {
		if r.Applicant != "申请人甲" {
			t.Fatalf("未领取列表不应混入其他申请人的记录，实际包含 %+v", r)
		}
		if r.PickedUp {
			t.Fatalf("未领取列表不应包含已领取的记录，实际包含 %+v", r)
		}
	}
}
