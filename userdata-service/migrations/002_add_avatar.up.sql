   BEGIN;

   CREATE TABLE user_avatars (
       user_id TEXT PRIMARY KEY REFERENCES users(discord_user_id) ON DELETE CASCADE,
       avatar_url TEXT NOT NULL,
       updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
   );

   CREATE TRIGGER user_avatars_set_updated_at
   BEFORE UPDATE ON user_avatars
   FOR EACH ROW
   EXECUTE FUNCTION set_updated_at();

   COMMIT;