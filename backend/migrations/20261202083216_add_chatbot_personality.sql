-- Modify "chatbot_settings" table
ALTER TABLE "chatbot_settings" ALTER COLUMN "greeting_text" DROP NOT NULL, ALTER COLUMN "off_topic_text" DROP NOT NULL, ALTER COLUMN "handoff_text" DROP NOT NULL, ADD COLUMN "personality" text NOT NULL DEFAULT 'friendly_female';
-- The replies saved before characters existed were the old defaults, not the
-- owner's own words: let them follow the character instead.
UPDATE "chatbot_settings" SET "greeting_text" = NULL WHERE "greeting_text" = 'สวัสดีค่ะ {name} ยินดีต้อนรับสู่ {business} สอบถามเรื่องห้องเช่าได้เลยนะคะ';
UPDATE "chatbot_settings" SET "off_topic_text" = NULL WHERE "off_topic_text" = 'ขออภัยค่ะ ตอบได้เฉพาะเรื่องห้องเช่าของ {business} เท่านั้นนะคะ';
UPDATE "chatbot_settings" SET "handoff_text" = NULL WHERE "handoff_text" = 'เรื่องนี้ขอให้เจ้าหน้าที่ตอบกลับนะคะ รอสักครู่ค่ะ';
