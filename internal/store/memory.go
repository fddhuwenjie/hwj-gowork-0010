package store

import (
	"errors"
	"sync"

	"microfilm-copy-service/internal/domain"
)

var (
	ErrFilmRollNotFound    = errors.New("胶片卷不存在")
	ErrCopyRequestNotFound = errors.New("复制申请不存在")
	ErrFilmRollExists      = errors.New("胶片卷已存在")
	ErrCopyRequestExists   = errors.New("复制申请已存在")
)

// MemoryStore 是线程安全的内存存储实现
type MemoryStore struct {
	mu           sync.RWMutex
	filmRolls    map[string]domain.FilmRoll
	copyRequests map[string]domain.CopyRequest
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		filmRolls:    make(map[string]domain.FilmRoll),
		copyRequests: make(map[string]domain.CopyRequest),
	}
}

func (s *MemoryStore) CreateFilmRoll(roll domain.FilmRoll) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.filmRolls[roll.ID]; exists {
		return ErrFilmRollExists
	}
	s.filmRolls[roll.ID] = roll
	return nil
}

func (s *MemoryStore) GetFilmRoll(id string) (domain.FilmRoll, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	roll, ok := s.filmRolls[id]
	if !ok {
		return domain.FilmRoll{}, ErrFilmRollNotFound
	}
	return roll, nil
}

func (s *MemoryStore) CreateCopyRequest(req domain.CopyRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.copyRequests[req.ID]; exists {
		return ErrCopyRequestExists
	}
	s.copyRequests[req.ID] = req
	return nil
}

func (s *MemoryStore) GetCopyRequest(id string) (domain.CopyRequest, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	req, ok := s.copyRequests[id]
	if !ok {
		return domain.CopyRequest{}, ErrCopyRequestNotFound
	}
	return req, nil
}

func (s *MemoryStore) UpdateCopyRequest(req domain.CopyRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.copyRequests[req.ID]; !ok {
		return ErrCopyRequestNotFound
	}
	s.copyRequests[req.ID] = req
	return nil
}

func (s *MemoryStore) ListCopyRequests(filter func(domain.CopyRequest) bool) []domain.CopyRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.CopyRequest
	for _, req := range s.copyRequests {
		if filter == nil || filter(req) {
			result = append(result, req)
		}
	}
	return result
}
