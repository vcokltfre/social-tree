-- Create "users" table
CREATE TABLE "public"."users" (
  "id" bigint NOT NULL,
  "username" text NOT NULL,
  "email" text NOT NULL,
  "avatar_url" text NULL,
  "pronouns" text NULL,
  "about" text NULL,
  "banned" boolean NOT NULL DEFAULT false,
  "ban_reason" text NULL,
  "created_at" timestamp NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "users_email_key" UNIQUE ("email"),
  CONSTRAINT "users_username_key" UNIQUE ("username")
);
-- Create index "idx_users_email" to table: "users"
CREATE INDEX "idx_users_email" ON "public"."users" ("email");
-- Create index "idx_users_username" to table: "users"
CREATE INDEX "idx_users_username" ON "public"."users" ("username");
-- Create "posts" table
CREATE TABLE "public"."posts" (
  "id" bigint NOT NULL,
  "parent" bigint NULL,
  "author_id" bigint NULL,
  "content" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "posts_author_id_fkey" FOREIGN KEY ("author_id") REFERENCES "public"."users" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "posts_parent_fkey" FOREIGN KEY ("parent") REFERENCES "public"."posts" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_posts_author_id" to table: "posts"
CREATE INDEX "idx_posts_author_id" ON "public"."posts" ("author_id");
-- Create index "idx_posts_parent" to table: "posts"
CREATE INDEX "idx_posts_parent" ON "public"."posts" ("parent");
-- Create "sessions" table
CREATE TABLE "public"."sessions" (
  "id" bigint NOT NULL,
  "user_id" bigint NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "expires_at" timestamp NOT NULL DEFAULT (now() + '30 days'::interval),
  PRIMARY KEY ("id"),
  CONSTRAINT "sessions_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_sessions_expires_at" to table: "sessions"
CREATE INDEX "idx_sessions_expires_at" ON "public"."sessions" ("expires_at");
-- Create index "idx_sessions_user_id" to table: "sessions"
CREATE INDEX "idx_sessions_user_id" ON "public"."sessions" ("user_id");
