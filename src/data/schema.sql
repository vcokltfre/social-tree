CREATE TABLE Users (
    id          BIGINT PRIMARY KEY,
    username    TEXT NOT NULL UNIQUE,
    email       TEXT NOT NULL UNIQUE,
    avatar_url  TEXT,
    pronouns    TEXT,
    about       TEXT,
    banned      BOOLEAN NOT NULL DEFAULT FALSE,
    ban_reason  TEXT,
    created_at  TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_username ON Users(username);
CREATE INDEX idx_users_email ON Users(email);

CREATE TABLE Sessions (
    id          BIGINT PRIMARY KEY,
    user_id     BIGINT REFERENCES Users(id) ON DELETE CASCADE,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMP NOT NULL DEFAULT NOW() + INTERVAL '30 days'
);

CREATE INDEX idx_sessions_user_id ON Sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON Sessions(expires_at);

CREATE TABLE Posts (
    id          BIGINT PRIMARY KEY,
    parent      BIGINT REFERENCES Posts(id) ON DELETE CASCADE,
    author_id   BIGINT REFERENCES Users(id) ON DELETE SET NULL,
    content     TEXT NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_posts_author_id ON Posts(author_id);
CREATE INDEX idx_posts_parent ON Posts(parent);
