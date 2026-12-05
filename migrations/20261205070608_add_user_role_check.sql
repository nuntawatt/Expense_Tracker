-- Add role column to users.
ALTER TABLE "users"
ADD COLUMN "role" varchar(20) NOT NULL DEFAULT 'user';

-- Restrict user roles.
ALTER TABLE "users"
ADD CONSTRAINT "chk_users_role"
CHECK ("role" IN ('user', 'admin'));