-- +goose Up
UPDATE rss_items
SET published = CAST(strftime('%s', published) AS INTEGER)
WHERE typeof(published) = 'text';

UPDATE rss_items
SET inserted_at = CAST(strftime('%s', inserted_at) AS INTEGER)
WHERE typeof(inserted_at) = 'text';

UPDATE fake_news
SET published = CAST(strftime('%s', published) AS INTEGER)
WHERE typeof(published) = 'text';

UPDATE site_count
SET updated_at = CAST(strftime('%s', updated_at) AS INTEGER)
WHERE typeof(updated_at) = 'text';

CREATE TABLE users_timestamp_backup AS
SELECT id, created_at, updated_at, email, email_confirmed, password_hash, is_admin
FROM users;

CREATE TABLE magic_links_timestamp_backup AS
SELECT id, created_at, updated_at, user_id, otp_hash, link_code, expires_at
FROM magic_links;

DROP TABLE magic_links;
DROP TABLE users;

CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    created_at INTEGER DEFAULT (unixepoch()),
    updated_at INTEGER DEFAULT (unixepoch()),
    email TEXT NOT NULL UNIQUE,
    email_confirmed BOOLEAN NOT NULL DEFAULT 0,
    password_hash TEXT,
    is_admin BOOLEAN NOT NULL DEFAULT 0
);
CREATE INDEX ix_users_email ON users(email);

CREATE TABLE magic_links (
    id INTEGER PRIMARY KEY,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    user_id INTEGER NOT NULL,
    otp_hash TEXT NOT NULL,
    link_code TEXT NOT NULL UNIQUE,
    expires_at INTEGER NOT NULL,
    FOREIGN KEY(user_id) REFERENCES users(id)
);
CREATE INDEX ix_magic_links_user_id_expires_at ON magic_links(user_id, expires_at);
CREATE INDEX ix_magic_links_link_code ON magic_links(link_code);
CREATE INDEX ix_magic_links_expires_at ON magic_links(expires_at);

INSERT INTO users (id, created_at, updated_at, email, email_confirmed, password_hash, is_admin)
SELECT id,
       CASE WHEN typeof(created_at) = 'text' THEN CAST(strftime('%s', created_at) AS INTEGER) ELSE created_at END,
       CASE WHEN typeof(updated_at) = 'text' THEN CAST(strftime('%s', updated_at) AS INTEGER) ELSE updated_at END,
       email, email_confirmed, password_hash, is_admin
FROM users_timestamp_backup;

INSERT INTO magic_links (id, created_at, updated_at, user_id, otp_hash, link_code, expires_at)
SELECT id,
       CASE WHEN typeof(created_at) = 'text' THEN CAST(strftime('%s', created_at) AS INTEGER) ELSE created_at END,
       CASE WHEN typeof(updated_at) = 'text' THEN CAST(strftime('%s', updated_at) AS INTEGER) ELSE updated_at END,
       user_id, otp_hash, link_code,
       CASE WHEN typeof(expires_at) = 'text' THEN CAST(strftime('%s', expires_at) AS INTEGER) ELSE expires_at END
FROM magic_links_timestamp_backup;

DROP TABLE magic_links_timestamp_backup;
DROP TABLE users_timestamp_backup;

-- +goose Down
UPDATE rss_items
SET published = datetime(published, 'unixepoch')
WHERE typeof(published) = 'integer';

UPDATE rss_items
SET inserted_at = datetime(inserted_at, 'unixepoch')
WHERE typeof(inserted_at) = 'integer';

UPDATE fake_news
SET published = datetime(published, 'unixepoch')
WHERE typeof(published) = 'integer';

UPDATE site_count
SET updated_at = datetime(updated_at, 'unixepoch')
WHERE typeof(updated_at) = 'integer';

CREATE TABLE users_timestamp_backup AS
SELECT id, created_at, updated_at, email, email_confirmed, password_hash, is_admin
FROM users;

CREATE TABLE magic_links_timestamp_backup AS
SELECT id, created_at, updated_at, user_id, otp_hash, link_code, expires_at
FROM magic_links;

DROP TABLE magic_links;
DROP TABLE users;

CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    email TEXT NOT NULL UNIQUE,
    email_confirmed BOOLEAN NOT NULL DEFAULT 0,
    password_hash TEXT,
    is_admin BOOLEAN NOT NULL DEFAULT 0
);
CREATE INDEX ix_users_email ON users(email);

CREATE TABLE magic_links (
    id INTEGER PRIMARY KEY,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_id INTEGER NOT NULL,
    otp_hash TEXT NOT NULL,
    link_code TEXT NOT NULL UNIQUE,
    expires_at DATETIME NOT NULL,
    FOREIGN KEY(user_id) REFERENCES users(id)
);
CREATE INDEX ix_magic_links_user_id_expires_at ON magic_links(user_id, expires_at);
CREATE INDEX ix_magic_links_link_code ON magic_links(link_code);
CREATE INDEX ix_magic_links_expires_at ON magic_links(expires_at);

INSERT INTO users (id, created_at, updated_at, email, email_confirmed, password_hash, is_admin)
SELECT id,
       CASE WHEN typeof(created_at) = 'integer' THEN datetime(created_at, 'unixepoch') ELSE created_at END,
       CASE WHEN typeof(updated_at) = 'integer' THEN datetime(updated_at, 'unixepoch') ELSE updated_at END,
       email, email_confirmed, password_hash, is_admin
FROM users_timestamp_backup;

INSERT INTO magic_links (id, created_at, updated_at, user_id, otp_hash, link_code, expires_at)
SELECT id,
       CASE WHEN typeof(created_at) = 'integer' THEN datetime(created_at, 'unixepoch') ELSE created_at END,
       CASE WHEN typeof(updated_at) = 'integer' THEN datetime(updated_at, 'unixepoch') ELSE updated_at END,
       user_id, otp_hash, link_code,
       CASE WHEN typeof(expires_at) = 'integer' THEN datetime(expires_at, 'unixepoch') ELSE expires_at END
FROM magic_links_timestamp_backup;

DROP TABLE magic_links_timestamp_backup;
DROP TABLE users_timestamp_backup;
