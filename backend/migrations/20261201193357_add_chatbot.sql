-- Create "chat_intents" table
CREATE TABLE "chat_intents" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "workspace_id" uuid NOT NULL,
  "key" text NOT NULL,
  "name" text NOT NULL,
  "examples" jsonb NOT NULL DEFAULT '[]',
  "reply_text" text NOT NULL,
  "active" boolean NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_chat_intents_workspace" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_chat_intents_key" to table: "chat_intents"
CREATE UNIQUE INDEX "idx_chat_intents_key" ON "chat_intents" ("workspace_id", "key");
-- Create index "idx_chat_intents_name" to table: "chat_intents"
CREATE UNIQUE INDEX "idx_chat_intents_name" ON "chat_intents" ("workspace_id", "name");
-- Create "chatbot_settings" table
CREATE TABLE "chatbot_settings" (
  "workspace_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "confidence_threshold" double precision NOT NULL,
  "greeting_text" text NOT NULL,
  "off_topic_text" text NOT NULL,
  "handoff_text" text NOT NULL,
  "knowledge" text NOT NULL DEFAULT '',
  PRIMARY KEY ("workspace_id"),
  CONSTRAINT "fk_chatbot_settings_workspace" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
