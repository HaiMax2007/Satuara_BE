package auditlog

import (
	"context"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
)

// Limit adalah jumlah maksimal entri log akses yang dikembalikan.
const Limit = 100

type auditLogService struct {
	repo contracts.AuditLogRepository
}

// NewAuditLogService membuat service log akses. Dependency dioper dari server (dependency injection).
func NewAuditLogService(repo contracts.AuditLogRepository) contracts.AuditLogService {
	return &auditLogService{repo: repo}
}

func (s *auditLogService) GetMyAuditLog(ctx context.Context, a dto.Actor) ([]dto.AuditEntry, error) {
	list, err := s.repo.FindByActor(ctx, a.UserID, Limit)
	if err != nil {
		return nil, err
	}
	res := make([]dto.AuditEntry, 0, len(list))
	for i := range list {
		res = append(res, dto.NewAuditEntry(&list[i]))
	}
	return res, nil
}
