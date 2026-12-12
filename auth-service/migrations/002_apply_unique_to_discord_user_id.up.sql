ALTER TABLE users
ADD CONSTRAINT users_discord_user_id_unique
UNIQUE (discord_user_id);