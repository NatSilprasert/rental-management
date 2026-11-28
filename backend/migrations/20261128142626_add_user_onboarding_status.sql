-- Modify "users" table
ALTER TABLE "users" ADD COLUMN "onboarding_completed_at" timestamptz NULL;
-- Backfill: people who already belong to a workspace have finished registering
UPDATE "users" SET "onboarding_completed_at" = now()
WHERE EXISTS (SELECT 1 FROM "workspace_members" WHERE "workspace_members"."user_id" = "users"."id");
