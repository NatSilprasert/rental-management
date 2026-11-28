-- Create "onboarding_referrals" table
CREATE TABLE "onboarding_referrals" (
  "user_id" uuid NOT NULL,
  "source" text NOT NULL,
  "detail" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("user_id"),
  CONSTRAINT "fk_onboarding_referrals_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
