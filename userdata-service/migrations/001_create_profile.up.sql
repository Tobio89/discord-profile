BEGIN;

CREATE TABLE user_profiles (
    user_id TEXT PRIMARY KEY REFERENCES users(discord_user_id) ON DELETE CASCADE,
    username VARCHAR(50) UNIQUE NOT NULL,
    discord_nick VARCHAR(100),
    location VARCHAR(100),
    about_me TEXT,
    updated_at TIMESTAMP WITH TIME ZONE
        NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER user_profiles_set_updated_at
BEFORE UPDATE ON user_profiles
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMIT;