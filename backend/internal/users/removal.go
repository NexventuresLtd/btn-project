package users

// Removal of users (SRS §6.3: never hard-deleted). A removed user is stamped removed_at / removed_by_id /
// removed_reason and made inactive: it cannot sign in, it drops out of the Users list and of every list of active
// people, while reports, approvals and the audit trail keep pointing at it. It keeps its email and can be restored,
// unchanged, from the "Removed" list.
//
//	GET    /api/users/removed        removed users, newest first      users.manage
//	DELETE /api/users/:id {reason}   remove                           users.manage
//	POST   /api/users/:id/restore    restore (active again)           users.manage

import (
	"time"

	"btn-ops/internal/audit"
	"btn-ops/internal/auth"
	"btn-ops/internal/db"
	"btn-ops/internal/httpx"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

// removedRow is one entry of the "Removed" list; it has the shape of the master-data rows (code is always null) plus the email.
type removedRow struct {
	ID        string    `json:"id"`
	Code      *string   `json:"code"`
	Name      string    `json:"name"`
	RemovedAt time.Time `json:"removedAt"`
	Reason    *string   `json:"reason"`
	RemovedBy string    `json:"removedBy"`
	Email     string    `json:"email"`
}

func (h *handler) listRemoved(c *fiber.Ctx) error {
	actor := auth.MustUser(c)
	rows, err := h.d.Pool.Query(httpx.Ctx(c), `SELECT u.id, NULL::text, u.name, u.removed_at, u.removed_reason, COALESCE(r.name, ''), u.email
		FROM "User" u LEFT JOIN "User" r ON r.id = u.removed_by_id
		WHERE u.removed_at IS NOT NULL AND ($1 OR u.role <> 'SUPER_ADMIN') ORDER BY u.removed_at DESC`, actor.IsSuperAdmin())
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[removedRow])
	if err != nil {
		return err
	}
	if items == nil {
		items = []removedRow{}
	}
	httpx.NoStore(c)
	return c.JSON(fiber.Map{"items": items})
}

func (h *handler) remove(c *fiber.Ctx) error {
	ctx := httpx.Ctx(c)
	actor := auth.MustUser(c)
	id := c.Params("id")
	reason, err := httpx.RemovalReason(c)
	if err != nil {
		return err
	}
	err = db.Tx(ctx, h.d.Pool, func(tx pgx.Tx) error {
		// Lock all super admins so the "last one" check cannot race.
		if _, err := tx.Exec(ctx, `SELECT id FROM "User" WHERE role='SUPER_ADMIN' ORDER BY id FOR UPDATE`); err != nil {
			return err
		}
		before, err := getUser(ctx, tx, id)
		if err != nil {
			return err
		}
		if before.RemovedAt != nil {
			return httpx.Conflict("records.already_removed")
		}
		if id == actor.ID {
			return httpx.BadRequest("users.cannot_remove_self", nil)
		}
		if err := requireSuperFor(actor, before.Role); err != nil {
			return err
		}
		if before.Role == auth.RoleSuperAdmin && before.IsActive {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM "User" WHERE role='SUPER_ADMIN' AND "isActive"`).Scan(&n); err != nil {
				return err
			}
			if n <= 1 {
				return httpx.Conflict("users.last_super")
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE "User" SET removed_at = now(), removed_by_id = $2, removed_reason = $3, "isActive" = false, "updatedAt" = now()
			WHERE id = $1 AND removed_at IS NULL`, id, actor.ID, reason)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("records.already_removed")
		}
		return audit.Record(c, tx, audit.Input{Action: "users.remove", Entity: "User", EntityID: id, Summary: "Removed: " + reason,
			Before: before, After: map[string]any{"removed": true, "reason": reason, "isActive": false}})
	})
	if err != nil {
		return err
	}
	if err := h.d.Auth.RevokeAllSessions(ctx, id, ""); err != nil {
		return err
	}
	h.d.Auth.InvalidateUser(id)
	return c.JSON(fiber.Map{"ok": true})
}

func (h *handler) restore(c *fiber.Ctx) error {
	ctx := httpx.Ctx(c)
	actor := auth.MustUser(c)
	id := c.Params("id")
	user, err := db.TxVal(ctx, h.d.Pool, func(tx pgx.Tx) (*PublicUser, error) {
		before, err := getUser(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		if before.RemovedAt == nil {
			return nil, httpx.Conflict("users.not_removed")
		}
		if err := requireSuperFor(actor, before.Role); err != nil {
			return nil, err
		}
		tag, err := tx.Exec(ctx, `UPDATE "User" SET removed_at = NULL, removed_by_id = NULL, removed_reason = NULL, "isActive" = true, "updatedAt" = now()
			WHERE id = $1 AND removed_at IS NOT NULL`, id)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, httpx.Conflict("users.not_removed")
		}
		after, err := getUser(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		return after, audit.Record(c, tx, audit.Input{Action: "users.restore", Entity: "User", EntityID: id, Summary: "Restored", Before: before, After: after})
	})
	if err != nil {
		return err
	}
	h.d.Auth.InvalidateUser(id)
	return c.JSON(fiber.Map{"user": user})
}
