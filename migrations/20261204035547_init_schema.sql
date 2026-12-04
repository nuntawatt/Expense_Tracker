-- Create "users" table
CREATE TABLE "users" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "name" character varying(100) NOT NULL,
  "email" character varying(255) NOT NULL,
  "password_hash" character varying(255) NOT NULL,
  "profile_url" text NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_users_deleted_at" to table: "users"
CREATE INDEX "idx_users_deleted_at" ON "users" ("deleted_at");
-- Create "categories" table
CREATE TABLE "categories" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "user_id" uuid NOT NULL,
  "name" character varying(100) NOT NULL,
  "type" character varying(20) NOT NULL,
  "is_default" boolean NOT NULL DEFAULT false,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_users_categories" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "idx_categories_deleted_at" to table: "categories"
CREATE INDEX "idx_categories_deleted_at" ON "categories" ("deleted_at");
-- Create "transactions" table
CREATE TABLE "transactions" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "user_id" uuid NOT NULL,
  "category_id" uuid NOT NULL,
  "type" character varying(20) NOT NULL,
  "amount" numeric(19,2) NOT NULL,
  "description" text NULL,
  "transaction_date" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_categories_transactions" FOREIGN KEY ("category_id") REFERENCES "categories" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "fk_users_transactions" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "idx_transactions_deleted_at" to table: "transactions"
CREATE INDEX "idx_transactions_deleted_at" ON "transactions" ("deleted_at");
-- Create "slips" table
CREATE TABLE "slips" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "user_id" uuid NOT NULL,
  "transaction_id" uuid NULL,
  "file_url" text NOT NULL,
  "verification_status" character varying(20) NOT NULL DEFAULT 'pending',
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_transactions_slips" FOREIGN KEY ("transaction_id") REFERENCES "transactions" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "fk_users_slips" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "idx_slips_deleted_at" to table: "slips"
CREATE INDEX "idx_slips_deleted_at" ON "slips" ("deleted_at");

-- Unique indexes for composite foreign keys.
CREATE UNIQUE INDEX "uq_categories_user_id_id"
ON "categories" ("user_id", "id");

CREATE UNIQUE INDEX "uq_transactions_user_id_id"
ON "transactions" ("user_id", "id");


-- Ensure transaction category belongs to the same user.
ALTER TABLE "transactions"
DROP CONSTRAINT "fk_categories_transactions";

ALTER TABLE "transactions"
ADD CONSTRAINT "fk_transactions_user_category"
FOREIGN KEY ("user_id", "category_id")
REFERENCES "categories" ("user_id", "id");


-- Ensure slip transaction belongs to the same user.
ALTER TABLE "slips"
DROP CONSTRAINT "fk_transactions_slips";

ALTER TABLE "slips"
ADD CONSTRAINT "fk_slips_user_transaction"
FOREIGN KEY ("user_id", "transaction_id")
REFERENCES "transactions" ("user_id", "id");


-- Validate transaction amounts.
ALTER TABLE "transactions"
ADD CONSTRAINT "chk_transactions_amount_positive"
CHECK ("amount" > 0);


-- Restrict transaction types.
ALTER TABLE "transactions"
ADD CONSTRAINT "chk_transactions_type"
CHECK ("type" IN ('income', 'expense'));

ALTER TABLE "categories"
ADD CONSTRAINT "chk_categories_type"
CHECK ("type" IN ('income', 'expense'));


-- Restrict slip verification status.
ALTER TABLE "slips"
ADD CONSTRAINT "chk_slips_verification_status"
CHECK ("verification_status" IN ('pending', 'verified', 'failed'));


-- Unique email among active users (case-insensitive).
CREATE UNIQUE INDEX "uq_users_email_active"
ON "users" (LOWER("email"))
WHERE "deleted_at" IS NULL;

-- Ensure transaction type matches category type.
CREATE UNIQUE INDEX "uq_categories_user_id_id_type"
ON "categories" ("user_id", "id", "type");

ALTER TABLE "transactions"
DROP CONSTRAINT "fk_transactions_user_category";

ALTER TABLE "transactions"
ADD CONSTRAINT "fk_transactions_user_category_type"
FOREIGN KEY ("user_id", "category_id", "type")
REFERENCES "categories" ("user_id", "id", "type");