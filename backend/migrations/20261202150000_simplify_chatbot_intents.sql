-- A custom reply is now a question guideline and a reply: the name and the
-- list of examples become one description of the questions it answers.
ALTER TABLE "chat_intents" ADD COLUMN "question" text NOT NULL DEFAULT '';
UPDATE "chat_intents"
SET "question" = "name" || CASE
  WHEN jsonb_array_length("examples") > 0
    THEN ' ตัวอย่างคำถาม: ' || (SELECT string_agg(e, ' | ') FROM jsonb_array_elements_text("examples") AS e)
  ELSE ''
END;
ALTER TABLE "chat_intents" ALTER COLUMN "question" DROP DEFAULT;
DROP INDEX "idx_chat_intents_name";
ALTER TABLE "chat_intents" DROP COLUMN "name", DROP COLUMN "examples";
