-- Modify "sessions" table
ALTER TABLE "sessions" ALTER COLUMN "id" SET DEFAULT gen_random_uuid();
-- Modify "users" table
ALTER TABLE "users" ALTER COLUMN "id" SET DEFAULT gen_random_uuid();
-- Modify "workspace_invitations" table
ALTER TABLE "workspace_invitations" ALTER COLUMN "id" SET DEFAULT gen_random_uuid();
-- Modify "workspaces" table
ALTER TABLE "workspaces" ALTER COLUMN "id" SET DEFAULT gen_random_uuid();
