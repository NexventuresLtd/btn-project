-- +goose Up
-- Users can be removed (SRS §6.3: records are never hard-deleted; deletion is a status change retained for audit).
-- A removed user carries removed_at / removed_by_id / removed_reason like the master data of 03270, is made inactive
-- (so it cannot sign in and drops out of every list of active people) and disappears from the Users list. Reports,
-- approvals and the audit trail keep pointing at it by id. It keeps its email: restoring brings it back unchanged.
-- DELETE is refused, so a user can only ever be removed with a reason.
ALTER TABLE "User" ADD COLUMN IF NOT EXISTS removed_at TIMESTAMP(3);
ALTER TABLE "User" ADD COLUMN IF NOT EXISTS removed_by_id TEXT REFERENCES "User"(id);
ALTER TABLE "User" ADD COLUMN IF NOT EXISTS removed_reason TEXT;
CREATE INDEX IF NOT EXISTS "User_removed_at_idx" ON "User" (removed_at) WHERE removed_at IS NOT NULL;
DROP TRIGGER IF EXISTS btn_forbid_delete ON "User";
CREATE TRIGGER btn_forbid_delete BEFORE DELETE ON "User" FOR EACH ROW EXECUTE FUNCTION btn_forbid_delete();
-- +goose Down
DROP TRIGGER IF EXISTS btn_forbid_delete ON "User";
DROP INDEX IF EXISTS "User_removed_at_idx";
ALTER TABLE "User" DROP COLUMN IF EXISTS removed_reason;
ALTER TABLE "User" DROP COLUMN IF EXISTS removed_by_id;
ALTER TABLE "User" DROP COLUMN IF EXISTS removed_at;
