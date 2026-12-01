-- +goose Up
-- One person can hold several roles (e.g. Finance + Sales + Production manager in a small office).
-- "role" stays the main role (home dashboard, label on records); "extraRoles" adds the others and the user
-- holds every permission of every role. The Super Administrator already holds everything and is never an extra role.
ALTER TABLE "User" ADD COLUMN IF NOT EXISTS "extraRoles" "Role"[] NOT NULL DEFAULT '{}';
ALTER TABLE "User" ADD CONSTRAINT "User_extraRoles_no_super" CHECK (NOT ('SUPER_ADMIN' = ANY ("extraRoles")));
CREATE INDEX IF NOT EXISTS "User_extraRoles_idx" ON "User" USING gin ("extraRoles");
-- +goose Down
DROP INDEX IF EXISTS "User_extraRoles_idx";
ALTER TABLE "User" DROP CONSTRAINT IF EXISTS "User_extraRoles_no_super";
ALTER TABLE "User" DROP COLUMN IF EXISTS "extraRoles";
