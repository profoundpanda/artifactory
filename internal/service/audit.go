// Package service implements the use cases. It is the only layer that makes
// permission decisions; transports translate requests into calls here.
package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

type Auditor struct{ store store.Audit }

func NewAuditor(st store.Audit) *Auditor { return &Auditor{store: st} }

func (a *Auditor) Record(ctx context.Context, actor *domain.User, action, targetType, targetID string, detail any) {
	e := &domain.AuditEntry{At: time.Now(), Action: action, TargetType: targetType, TargetID: targetID}
	if actor != nil {
		e.ActorID, e.ActorEmail = actor.ID, actor.Email
	}
	if detail != nil {
		e.Detail, _ = json.Marshal(detail)
	}
	if err := a.store.AppendAudit(ctx, e); err != nil {
		slog.Error("audit write failed", "action", action, "err", err)
	}
}

func (a *Auditor) List(ctx context.Context, actor *domain.User, f store.AuditFilter) ([]domain.AuditEntry, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	return a.store.ListAudit(ctx, f)
}
