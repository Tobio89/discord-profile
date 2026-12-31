package data

import (
	"context"
	"database/sql"
	"discord-profile/userdata-service/internal/ports"
	"errors"
	"fmt"
	"time"
)

const dbTimeout = time.Second * 3

type PostgresRepository struct {
	Conn *sql.DB
}

// Compile-time check that this adapter implements the interface
var _ ports.Repository = (*PostgresRepository)(nil)

func NewPostgresRepository(conn *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		Conn: conn,
	}
}

// Creates a new profile in the database, or updates the nickname field
// Does not modify any other field.
func (u *PostgresRepository) CreateOrUpdateNewProfile(newProfile ports.CreateProfileRequest) (ports.CreateProfileResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	var wasInserted bool
	result := ports.CreateProfileResult{}
	stmt := `
		INSERT INTO user_profiles (
				user_id,
				username,
				discord_nick
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id)
		DO UPDATE SET
				discord_nick = EXCLUDED.discord_nick
		WHERE user_profiles.discord_nick IS DISTINCT FROM EXCLUDED.discord_nick
		RETURNING (xmax = 0) AS was_inserted;
	`

	err := u.Conn.QueryRowContext(ctx, stmt,
		newProfile.UserID,
		newProfile.Username,
		newProfile.DiscordNick,
	).Scan(&wasInserted)

	if errors.Is(err, sql.ErrNoRows) {
		// Profile existed and discord_nick was unchanged.
		result.Created = false
		result.Updated = false
		return result, nil
	}

	if err != nil {
		return result, fmt.Errorf("upsert user profile: %w", err)
	}

	if wasInserted {
		// New profile
		result.Created = true
		result.Updated = false
		return result, nil
	} else {
		// Existing profile updated.
		result.Created = false
		result.Updated = true
		return result, nil
	}
}

func (u *PostgresRepository) GetMyProfile(userID string) (ports.Profile, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	result := ports.Profile{}
	stmt := `
		SELECT user_id, username,
			COALESCE(discord_nick, ''),
			COALESCE(location, ''),
			COALESCE(about_me, ''),
			updated_at
		FROM user_profiles
		WHERE user_id = $1;
	`

	err := u.Conn.QueryRowContext(ctx, stmt, userID).Scan(
		&result.UserID,
		&result.Username,
		&result.DiscordNick,
		&result.Location,
		&result.AboutMe,
		&result.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return result, fmt.Errorf("No user matching %s", userID)
	}

	if err != nil {
		return result, fmt.Errorf("Error while finding user profile: %w", err)
	}

	return result, nil
}

// Creates a new avatar in the database, or updates the avatar URL field
func (u *PostgresRepository) CreateOrUpdateUserAvatar(avatar ports.CreateAvatarRequest) (ports.CreateAvatarResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	var wasInserted bool
	result := ports.CreateAvatarResult{}
	stmt := `
       INSERT INTO user_avatars (user_id, avatar_url)
       VALUES ($1, $2)
       ON CONFLICT (user_id)
       DO UPDATE SET avatar_url = EXCLUDED.avatar_url
       WHERE user_avatars.avatar_url IS DISTINCT FROM EXCLUDED.avatar_url
       RETURNING (xmax = 0) AS was_inserted;
   `

	err := u.Conn.QueryRowContext(ctx, stmt,
		avatar.UserID,
		avatar.AvatarURL,
	).Scan(&wasInserted)

	if errors.Is(err, sql.ErrNoRows) {
		// Profile existed and discord_nick was unchanged.
		result.Created = false
		result.Updated = false
		return result, nil
	}

	if err != nil {
		return result, fmt.Errorf("upsert user profile: %w", err)
	}

	if wasInserted {
		// New profile
		result.Created = true
		result.Updated = false
		return result, nil
	} else {
		// Existing profile updated.
		result.Created = false
		result.Updated = true
		return result, nil
	}
}

func (u *PostgresRepository) GetUserAvatar(userID string) (ports.Avatar, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	result := ports.Avatar{}
	stmt := `
		SELECT user_id, avatar_url FROM user_avatars WHERE user_id = $1
	`

	err := u.Conn.QueryRowContext(ctx, stmt, userID).Scan(
		&result.UserID,
		&result.AvatarURL,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return result, fmt.Errorf("No user matching %s", userID)
	}

	if err != nil {
		return result, fmt.Errorf("Error while finding user profile: %w", err)
	}

	return result, nil
}
