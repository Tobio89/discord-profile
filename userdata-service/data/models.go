package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const dbTimeout = time.Second * 3

var db *sql.DB

type PostgresRepository struct {
	Conn *sql.DB
}

func NewPostgresRepository(conn *sql.DB) *PostgresRepository {
	db = conn

	return &PostgresRepository{
		Conn: conn,
	}
}

// DB Models
type Profile struct {
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	DiscordNick string    `json:"discord_nick"`
	Location    string    `json:"location"`
	AboutMe     string    `json:"about_me"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Request DTOs
type CreateProfileRequest struct {
	UserID      string
	Username    string
	DiscordNick string
}
type CreateProfileResult struct {
	Created bool
	Updated bool
}

// Creates a new profile in the database, or updates the nickname field
// Does not modify any other field.
func (u *PostgresRepository) CreateOrUpdateNewProfile(newProfile CreateProfileRequest) (CreateProfileResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	var wasInserted bool
	result := CreateProfileResult{}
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
