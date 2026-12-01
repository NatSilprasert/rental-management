-- Modify "rooms" table
ALTER TABLE "rooms" ADD COLUMN "latitude" double precision NULL, ADD COLUMN "longitude" double precision NULL;
-- Create "room_photos" table
CREATE TABLE "room_photos" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "workspace_id" uuid NOT NULL,
  "room_id" uuid NOT NULL,
  "key" text NOT NULL,
  "content_type" text NOT NULL,
  "size" bigint NOT NULL,
  "position" bigint NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_room_photos_workspace" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_rooms_photos" FOREIGN KEY ("room_id") REFERENCES "rooms" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_room_photos_key" to table: "room_photos"
CREATE UNIQUE INDEX "idx_room_photos_key" ON "room_photos" ("key");
-- Create index "idx_room_photos_order" to table: "room_photos"
CREATE INDEX "idx_room_photos_order" ON "room_photos" ("room_id", "position");
