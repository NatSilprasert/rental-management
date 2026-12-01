-- Create "rooms" table
CREATE TABLE "rooms" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "workspace_id" uuid NOT NULL,
  "project_name" text NOT NULL,
  "address" text NOT NULL DEFAULT '',
  "building" text NOT NULL DEFAULT '',
  "floor" text NOT NULL DEFAULT '',
  "number" text NOT NULL,
  "type" text NOT NULL,
  "size_sqm" numeric(8,2) NULL,
  "bedrooms" smallint NULL,
  "bathrooms" smallint NULL,
  "status" text NOT NULL,
  "available_from" date NULL,
  "rent" bigint NULL,
  "deposit" bigint NULL,
  "facilities" jsonb NOT NULL DEFAULT '[]',
  "amenities" jsonb NOT NULL DEFAULT '[]',
  "description" text NOT NULL DEFAULT '',
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_rooms_workspace" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_rooms_deleted_at" to table: "rooms"
CREATE INDEX "idx_rooms_deleted_at" ON "rooms" ("deleted_at");
-- Create index "idx_rooms_number" to table: "rooms"
CREATE UNIQUE INDEX "idx_rooms_number" ON "rooms" ("workspace_id", "project_name", "building", "number") WHERE (deleted_at IS NULL);
-- Create index "idx_rooms_workspace_status" to table: "rooms"
CREATE INDEX "idx_rooms_workspace_status" ON "rooms" ("workspace_id", "status");
