-- Create "users" table
CREATE TABLE "users" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "google_sub" text NOT NULL,
  "email" text NOT NULL,
  "name" text NOT NULL DEFAULT '',
  "avatar_url" text NOT NULL DEFAULT '',
  PRIMARY KEY ("id")
);
-- Create index "idx_users_email" to table: "users"
CREATE UNIQUE INDEX "idx_users_email" ON "users" ("email");
-- Create index "idx_users_google_sub" to table: "users"
CREATE UNIQUE INDEX "idx_users_google_sub" ON "users" ("google_sub");
-- Create "sessions" table
CREATE TABLE "sessions" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "user_id" uuid NOT NULL,
  "token_hash" text NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "user_agent" text NOT NULL DEFAULT '',
  "ip" text NOT NULL DEFAULT '',
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_sessions_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_sessions_expires_at" to table: "sessions"
CREATE INDEX "idx_sessions_expires_at" ON "sessions" ("expires_at");
-- Create index "idx_sessions_token_hash" to table: "sessions"
CREATE UNIQUE INDEX "idx_sessions_token_hash" ON "sessions" ("token_hash");
-- Create index "idx_sessions_user_id" to table: "sessions"
CREATE INDEX "idx_sessions_user_id" ON "sessions" ("user_id");
-- Create "workspaces" table
CREATE TABLE "workspaces" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "name" text NOT NULL,
  "owner_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_workspaces_owner" FOREIGN KEY ("owner_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_workspaces_deleted_at" to table: "workspaces"
CREATE INDEX "idx_workspaces_deleted_at" ON "workspaces" ("deleted_at");
-- Create index "idx_workspaces_owner_id" to table: "workspaces"
CREATE INDEX "idx_workspaces_owner_id" ON "workspaces" ("owner_id");
-- Create "workspace_invitations" table
CREATE TABLE "workspace_invitations" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "workspace_id" uuid NOT NULL,
  "email" text NOT NULL,
  "role" text NOT NULL,
  "token_hash" text NOT NULL,
  "invited_by_id" uuid NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "accepted_at" timestamptz NULL,
  "accepted_by_id" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_workspace_invitations_invited_by" FOREIGN KEY ("invited_by_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_workspace_invitations_workspace" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_workspace_invitations_email" to table: "workspace_invitations"
CREATE INDEX "idx_workspace_invitations_email" ON "workspace_invitations" ("email");
-- Create index "idx_workspace_invitations_token_hash" to table: "workspace_invitations"
CREATE UNIQUE INDEX "idx_workspace_invitations_token_hash" ON "workspace_invitations" ("token_hash");
-- Create index "idx_workspace_invitations_workspace_id" to table: "workspace_invitations"
CREATE INDEX "idx_workspace_invitations_workspace_id" ON "workspace_invitations" ("workspace_id");
-- Create "workspace_members" table
CREATE TABLE "workspace_members" (
  "workspace_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "role" text NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("workspace_id", "user_id"),
  CONSTRAINT "fk_workspace_members_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_workspace_members_workspace" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_workspace_members_user_id" to table: "workspace_members"
CREATE INDEX "idx_workspace_members_user_id" ON "workspace_members" ("user_id");
