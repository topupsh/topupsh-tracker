// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

//go:generate mockgen -source=charge.go -destination=mocks/charge.go -package=mocks

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

var (
	// ErrRequestConflict is returned when a request ID is reused for
	// another request: a charge of a different org, user or number of
	// credits, or a refund of another charge.
	ErrRequestConflict = errors.New("request id was used for another request")
	// ErrNotCharged is returned when refunding a refused charge.
	ErrNotCharged = errors.New("charge was refused")
)

type (
	// ChargeRepository charges and refunds credits, each in one
	// transaction with its ledger entries.
	ChargeRepository interface {
		// Charge spends -e.Amount credits of e's user if their plans and
		// grants allow it: from the plans' windows while every limit has
		// room, then from the user's unexpired grants, oldest first. It stores the outcome as a spend or refusal
		// entry with e's RequestID; when that request was charged before,
		// it returns that entry instead. While the service's switch is off
		// it stores nothing and returns Limited false. It returns
		// ErrNotFound for an unknown service and ErrRequestConflict for a
		// reused request ID.
		Charge(ctx context.Context, e model.LedgerEntry, nextID func() int64) (ChargeResult, error)
		// Refund gives the spend of chargeRequestID back to the windows and
		// buckets it came from, once, at at, as a refund entry with
		// requestID; a retry returns that entry, and so does refunding the
		// spend again with another request ID. Windows that reset and
		// buckets that expired by then get nothing back. It
		// returns ErrNotFound for an unknown service or charge (except
		// while the switch is off, when an unknown charge is a no-op),
		// ErrNotCharged for a refused charge and ErrRequestConflict for a
		// request ID used by another request.
		Refund(ctx context.Context, serviceID int64, requestID, chargeRequestID string, at time.Time, nextID func() int64) (RefundResult, error)
	}

	// ChargeResult is a charge's spend or refusal entry.
	ChargeResult struct {
		// Limited is false while the service's switch is off: nothing was
		// spent or stored.
		Limited bool
		Entry   model.LedgerEntry
		// RenewsAt is when the window that refused a refusal entry
		// resets; nil on a spend and on a no-plan refusal.
		RenewsAt *time.Time
	}

	// RefundResult is a charge's refund entry.
	RefundResult struct {
		// Limited is false for an unknown charge while the service's
		// switch is off.
		Limited bool
		Refund  model.LedgerEntry
	}

	chargeRepository struct {
		db *gorm.DB
	}
)

// NewChargeRepository returns a GORM-backed charge repository.
func NewChargeRepository(db *gorm.DB) ChargeRepository {
	return &chargeRepository{db: db}
}

func (r *chargeRepository) Charge(ctx context.Context, e model.LedgerEntry, nextID func() int64) (ChargeResult, error) {
	var rs ChargeResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		s, err := lockService(tx, e.ServiceID)
		if err != nil || !s.Enabled {
			return err
		}
		rs.Limited = true
		prev, err := findRequest(tx, e.ServiceID, *e.RequestID)
		if err == nil {
			// A refusal entry keeps no credits to compare.
			if prev.EntryType != model.EntryTypeSpend && prev.EntryType != model.EntryTypeRefusal ||
				prev.OrgMappingID != OrgMappingID(e.ServiceID, e.OrgID) || prev.UserMappingID != UserMappingID(e.ServiceID, e.OrgID, e.UserID) ||
				prev.EntryType == model.EntryTypeSpend && prev.Amount != e.Amount {
				return ErrRequestConflict
			}
			prev.OrgID, prev.UserID, prev.Operation = e.OrgID, e.UserID, e.Operation
			rs.Entry = prev
			rs.RenewsAt, err = renewsAt(tx, prev)
			return err
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if e.OrgMappingID, e.UserMappingID, err = mapUser(tx, nextID, e.ServiceID, e.OrgID, e.UserID); err != nil {
			return err
		}
		if e.OperationMappingID, err = mapOperation(tx, nextID, e.ServiceID, e.Operation); err != nil {
			return err
		}
		l := ledger{tx: tx, service: s, subject: e, nextID: nextID}
		if rs.Entry, err = l.spend(-e.Amount); err != nil {
			return err
		}
		rs.RenewsAt, err = renewsAt(tx, rs.Entry)
		return err
	})
	if err != nil {
		return ChargeResult{}, err
	}
	return rs, nil
}

func (r *chargeRepository) Refund(ctx context.Context, serviceID int64, requestID, chargeRequestID string, at time.Time, nextID func() int64) (RefundResult, error) {
	var rs RefundResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		s, err := lockService(tx, serviceID)
		if err != nil {
			return err
		}
		c, err := findRequest(tx, serviceID, chargeRequestID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if !s.Enabled {
				return nil
			}
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		rs.Limited = true
		switch c.EntryType {
		case model.EntryTypeSpend:
		case model.EntryTypeRefusal:
			return ErrNotCharged
		default:
			return ErrNotFound
		}
		ms, err := externalIDs(tx, c.ServiceID, []int64{c.UserMappingID})
		if err != nil {
			return err
		}
		c.OrgID, c.UserID = ms[c.UserMappingID].OrgID, ms[c.UserMappingID].UserID
		if c.Operation, err = operationName(tx, c.ServiceID, c.OperationMappingID); err != nil {
			return err
		}
		rs.Refund, err = findRequest(tx, serviceID, requestID)
		switch {
		case err == nil:
			if rs.Refund.RefundOf == nil || *rs.Refund.RefundOf != c.ID {
				return ErrRequestConflict
			}
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		default:
			err = tx.Where("refund_of = ?", c.ID).First(&rs.Refund).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				l := ledger{tx: tx, service: s, subject: c, nextID: nextID}
				rs.Refund, err = l.refund(c.ID, -c.Amount, requestID, at)
				return err
			}
			if err != nil {
				return err
			}
		}
		rs.Refund.OrgID, rs.Refund.UserID, rs.Refund.Operation = c.OrgID, c.UserID, c.Operation
		return nil
	})
	if err != nil {
		return RefundResult{}, err
	}
	return rs, nil
}

// findRequest finds the service's ledger entry of requestID.
func findRequest(tx *gorm.DB, serviceID int64, requestID string) (model.LedgerEntry, error) {
	var e model.LedgerEntry
	err := tx.Where("service_id = ? AND request_id = ?", serviceID, requestID).First(&e).Error
	return e, err
}

// lockService reads the service and locks its row until the transaction
// ends, which serializes the service's balance changes: concurrent charges
// can't overspend, and each ledger entry's balance follows the one before.
func lockService(tx *gorm.DB, id int64) (model.Service, error) {
	var s model.Service
	err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).First(&s, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Service{}, ErrNotFound
	}
	return s, err
}

// renewsAt is when the window that refused e resets; nil when e is no
// refusal or no window refused it.
func renewsAt(tx *gorm.DB, e model.LedgerEntry) (*time.Time, error) {
	if e.EntryType != model.EntryTypeRefusal || e.WindowID == 0 {
		return nil, nil
	}
	var w model.WindowUsage
	if err := tx.First(&w, e.WindowID).Error; err != nil {
		return nil, err
	}
	at := w.ResetsAt.UTC()
	return &at, nil
}

// ledger changes one user's windows and buckets inside a transaction that
// holds the service lock, writing a ledger entry for every change. subject
// holds the user, the operation and, for a charge, the request.
type ledger struct {
	tx      *gorm.DB
	service model.Service
	subject model.LedgerEntry
	nextID  func() int64
}

// spend charges credits, or refuses them, and returns the spend or
// refusal entry.
func (l *ledger) spend(credits int64) (model.LedgerEntry, error) {
	now := l.subject.CreatedAt
	room, err := l.room(now, true)
	if err != nil {
		return model.LedgerEntry{}, err
	}
	var buckets []model.CreditBucket
	if err := l.where(l.tx.Model(&model.CreditBucket{})).
		Where("expires_at > ? AND remaining > 0", now).
		Order("created_at, id").Find(&buckets).Error; err != nil {
		return model.LedgerEntry{}, err
	}
	var grants int64
	for _, b := range buckets {
		grants += b.Remaining
	}
	e := l.subject
	e.ID = l.nextID()
	if !room.unlimited && room.credits+grants < credits {
		e.EntryType, e.Amount, e.AvailableAfter = model.EntryTypeRefusal, 0, room.available(grants)
		e.RefusalReason = model.RefusalReasonNoPlan
		if w := room.tightest(); w != nil {
			e.RefusalReason, e.WindowID = model.RefusalReasonOrgLimit, w.Usage.ID
			if w.Limit.LimitScope == model.LimitScopeUser {
				e.RefusalReason = model.RefusalReasonUserLimit
			}
		}
		return l.write(e)
	}

	fromPlan := credits
	if !room.unlimited {
		fromPlan = min(credits, room.credits)
	}
	if fromPlan > 0 && len(room.windows) > 0 {
		spends := make([]model.WindowSpend, len(room.windows))
		for i, w := range room.windows {
			if err := l.tx.Model(&model.WindowUsage{}).Where("id = ?", w.Usage.ID).
				Update("used", gorm.Expr("used + ?", fromPlan)).Error; err != nil {
				return model.LedgerEntry{}, err
			}
			spends[i] = model.WindowSpend{ID: l.nextID(), EntryID: e.ID, WindowID: w.Usage.ID, Credits: fromPlan}
		}
		if err := l.tx.Create(&spends).Error; err != nil {
			return model.LedgerEntry{}, err
		}
	}
	need := credits - fromPlan
	var spends []model.ChargeSpend
	for _, b := range buckets {
		if need == 0 {
			break
		}
		take := min(b.Remaining, need)
		if err := l.tx.Model(&model.CreditBucket{}).Where("id = ?", b.ID).
			Update("remaining", gorm.Expr("remaining - ?", take)).Error; err != nil {
			return model.LedgerEntry{}, err
		}
		spends = append(spends, model.ChargeSpend{ID: l.nextID(), EntryID: e.ID, BucketID: b.ID, Credits: take})
		need -= take
	}
	if len(spends) > 0 {
		if err := l.tx.Create(&spends).Error; err != nil {
			return model.LedgerEntry{}, err
		}
	}
	room.credits -= fromPlan
	e.EntryType, e.Amount, e.AvailableAfter = model.EntryTypeSpend, -credits, room.available(grants-(credits-fromPlan))
	return l.write(e)
}

// refund gives the spend entry spendID of credits back to its windows and
// buckets and writes the refund entry of requestID.
func (l *ledger) refund(spendID, credits int64, requestID string, at time.Time) (model.LedgerEntry, error) {
	var spends []model.ChargeSpend
	if err := l.tx.Where("entry_id = ?", spendID).Find(&spends).Error; err != nil {
		return model.LedgerEntry{}, err
	}
	var back, fromGrants int64
	for _, sp := range spends {
		fromGrants += sp.Credits
		res := l.tx.Model(&model.CreditBucket{}).Where("id = ? AND expires_at > ?", sp.BucketID, at).
			Update("remaining", gorm.Expr("remaining + ?", sp.Credits))
		if res.Error != nil {
			return model.LedgerEntry{}, res.Error
		}
		back += sp.Credits * res.RowsAffected
	}
	var windowSpends []model.WindowSpend
	if err := l.tx.Where("entry_id = ?", spendID).Find(&windowSpends).Error; err != nil {
		return model.LedgerEntry{}, err
	}
	// The plan's part comes back when any window it counted against is
	// still open, or when it counted against none: an unlimited plan.
	planBack := credits - fromGrants
	if len(windowSpends) > 0 {
		planBack = 0
	}
	for _, ws := range windowSpends {
		res := l.tx.Model(&model.WindowUsage{}).Where("id = ? AND resets_at > ?", ws.WindowID, at).
			Update("used", gorm.Expr("used - ?", ws.Credits))
		if res.Error != nil {
			return model.LedgerEntry{}, res.Error
		}
		if res.RowsAffected > 0 {
			planBack = ws.Credits
		}
	}
	room, err := l.room(at, false)
	if err != nil {
		return model.LedgerEntry{}, err
	}
	balance, err := l.balance(at)
	if err != nil {
		return model.LedgerEntry{}, err
	}
	s := l.subject
	return l.write(model.LedgerEntry{
		ID: l.nextID(), CreatedAt: at, ServiceID: s.ServiceID, OrgMappingID: s.OrgMappingID, UserMappingID: s.UserMappingID,
		OrgID: s.OrgID, UserID: s.UserID, EntryType: model.EntryTypeRefund, RequestID: &requestID, RefundOf: &spendID,
		Amount: back + planBack, AvailableAfter: room.available(balance), OperationMappingID: s.OperationMappingID, Operation: s.Operation,
	})
}

// LimitWindow is a limit with the usage of its window at one time.
type LimitWindow struct {
	Limit model.PlanLimit
	// Usage is the window's row. Its ID is 0 when the window has none
	// yet, and its times are zero when such a window is a session that
	// has not started.
	Usage model.WindowUsage
}

// planRoom is what a user's plans let them spend at one time.
type planRoom struct {
	// unlimited is true for a plan without limits.
	unlimited bool
	// credits is the least room of the windows: 0 without a plan.
	credits int64
	windows []LimitWindow
}

// tightest is the window with the least room, org windows first; nil
// without windows.
func (r planRoom) tightest() *LimitWindow {
	var t *LimitWindow
	for i := range r.windows {
		w := &r.windows[i]
		if t == nil || w.Limit.Credits-w.Usage.Used < t.Limit.Credits-t.Usage.Used {
			t = w
		}
	}
	return t
}

// available is what the user can spend with grants credits of grants:
// nil while the plan has no limit.
func (r planRoom) available(grants int64) *int64 {
	if r.unlimited {
		return nil
	}
	a := r.credits + grants
	return &a
}

// room reads what the user's plans let them spend at at. With create, it
// stores the windows that have no row at at yet, so a spend can count
// against them.
func (l *ledger) room(at time.Time, create bool) (planRoom, error) {
	plans, err := subjectPlans(l.tx, l.service, l.subject.OrgMappingID, l.subject.UserMappingID)
	if err != nil || plans.User == nil {
		return planRoom{}, err
	}
	var r planRoom
	limits := plans.Limits()
	if len(limits) == 0 {
		r.unlimited = true
		return r, nil
	}
	for i, lim := range limits {
		w, err := currentWindow(l.tx, l.subject.ServiceID, l.subject.OrgMappingID, l.subject.UserMappingID, lim, at)
		if err != nil {
			return planRoom{}, err
		}
		if w.ID == 0 && create {
			w.ID = l.nextID()
			w.StartedAt, w.ResetsAt = WindowBounds(lim, at)
			if err := l.tx.Create(&w).Error; err != nil {
				return planRoom{}, err
			}
		}
		left := max(lim.Credits-w.Used, 0)
		if i == 0 || left < r.credits {
			r.credits = left
		}
		r.windows = append(r.windows, LimitWindow{Limit: lim, Usage: w})
	}
	return r, nil
}

// currentWindow returns the window of lim open at at for a user of an
// org, by their mapping IDs, or one without an ID when it has no row: a
// fixed window with its bounds, a session with zero times.
func currentWindow(q *gorm.DB, serviceID, org, user int64, lim model.PlanLimit, at time.Time) (model.WindowUsage, error) {
	if lim.LimitScope == model.LimitScopeOrg {
		user = 0
	}
	w := model.WindowUsage{
		ServiceID: serviceID, OrgMappingID: org, UserMappingID: user,
		WindowType: lim.WindowType, PeriodUnit: lim.PeriodUnit, PeriodCount: lim.PeriodCount,
	}
	err := q.Where("service_id = ? AND org_mapping_id = ? AND user_mapping_id = ? AND window_type = ? AND period_unit = ? AND period_count = ? AND started_at <= ? AND resets_at > ?",
		serviceID, org, user, lim.WindowType, lim.PeriodUnit, lim.PeriodCount, at, at).
		Order("started_at DESC").First(&w).Error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return w, err
	}
	if lim.WindowType == model.WindowTypeFixed {
		w.StartedAt, w.ResetsAt = WindowBounds(lim, at)
	}
	return w, nil
}

// write stores e, by the service, with the user's balance after it.
func (l *ledger) write(e model.LedgerEntry) (model.LedgerEntry, error) {
	balance, err := l.balance(e.CreatedAt)
	if err != nil {
		return model.LedgerEntry{}, err
	}
	e.BalanceAfter, e.ActorType = balance, model.ActorTypeService
	if err := l.tx.Create(&e).Error; err != nil {
		return model.LedgerEntry{}, err
	}
	return e, nil
}

// balance is the user's unexpired credits at at.
func (l *ledger) balance(at time.Time) (int64, error) {
	var balance int64
	err := l.where(l.tx.Model(&model.CreditBucket{})).Where("expires_at > ?", at).
		Select("COALESCE(SUM(remaining), 0)").Scan(&balance).Error
	return balance, err
}

// where narrows q to the user's rows.
func (l *ledger) where(q *gorm.DB) *gorm.DB {
	return q.Where("service_id = ? AND org_mapping_id = ? AND user_mapping_id = ?", l.subject.ServiceID, l.subject.OrgMappingID, l.subject.UserMappingID)
}
