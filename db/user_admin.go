package db

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const (
	RoleAdministrator = "administrator"
	RoleOperator      = "operator"
	RoleViewer        = "viewer"
)

func ValidUserRole(role string) bool {
	return role == RoleAdministrator || role == RoleOperator || role == RoleViewer
}

func (d *DB) UserRole(ctx context.Context, id int64, username string) (role string, err error) {
	err = d.QueryRowContext(ctx, `SELECT role FROM users WHERE id=$1 AND lower(username)=lower($2) AND disabled_at IS NULL`, id, username).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return role, err
}

// ManagedUser excludes credential material from the account list.
type ManagedUser struct {
	ID           int64      `json:"id"`
	Username     string     `json:"username"`
	DisplayName  string     `json:"display_name"`
	Source       string     `json:"source"`
	IsBreakGlass bool       `json:"is_break_glass"`
	DisabledAt   *time.Time `json:"disabled_at,omitempty"`
	Role         string     `json:"role"`
}

func (d *DB) ListManagedUsers(ctx context.Context) ([]ManagedUser, error) {
	rows, err := d.QueryContext(ctx, `SELECT id, username, display_name, source, is_break_glass, disabled_at, role
FROM users ORDER BY lower(username), id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]ManagedUser, 0)
	for rows.Next() {
		var u ManagedUser
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Source, &u.IsBreakGlass, &u.DisabledAt, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// ProvisionUser creates the account and its external identity in one transaction.
func (d *DB) ProvisionUser(ctx context.Context, n NewUser, role, provider, subject string) error {
	username := strings.TrimSpace(n.Username)
	if err := validUsername(username); err != nil {
		return err
	}
	if !ValidUserRole(role) {
		return ErrUserInvalid
	}
	switch n.Source {
	case UserSourceLocal:
		if n.PasswordHash == "" || provider != "" || subject != "" {
			return ErrUserInvalid
		}
	case UserSourceLDAP, UserSourceSAML:
		if n.PasswordHash != "" || !strings.HasPrefix(provider, n.Source+":") || strings.TrimSpace(subject) == "" {
			return ErrUserInvalid
		}
	default:
		return ErrUserInvalid
	}
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO users (username, display_name, password_hash, source, role)
VALUES ($1, $2, NULLIF($3, ''), $4, $5) RETURNING id`, username, n.DisplayName, n.PasswordHash, n.Source, role).Scan(&id)
	if userUniqueViolation(err, "uq_users_username_lower") {
		return ErrUsernameTaken
	}
	if err != nil {
		return err
	}
	if provider != "" {
		_, err = tx.ExecContext(ctx, `INSERT INTO user_identities (user_id, provider_id, subject) VALUES ($1, $2, $3)`, id, provider, subject)
		if userUniqueViolation(err, "uq_user_identities_provider_subject") {
			return ErrIdentityLinked
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UpdateManagedUser protects the recovery account and revokes sessions on access changes.
func (d *DB) UpdateManagedUser(ctx context.Context, id int64, role string, disabled bool) (bool, error) {
	if !ValidUserRole(role) {
		return false, ErrUserInvalid
	}
	return d.updateUserAndRevoke(ctx, id, `UPDATE users SET role=$2,
disabled_at=CASE WHEN $3 THEN COALESCE(disabled_at, now()) END, updated_at=now()
WHERE id=$1 AND NOT is_break_glass`, role, disabled)
}

// ResetManagedPassword compares the previous hash for self-service changes.
// An administrator passes nil and can reset a regular local account.
func (d *DB) ResetManagedPassword(ctx context.Context, id int64, hash string, previous *string) (bool, error) {
	return d.updateUserAndRevoke(ctx, id, `UPDATE users SET password_hash=$2, updated_at=now()
WHERE id=$1 AND source='local' AND NOT is_break_glass AND ($3::text IS NULL OR password_hash=$3)`, hash, previous)
}

func (d *DB) updateUserAndRevoke(ctx context.Context, id int64, query string, args ...any) (bool, error) {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, query, append([]any{id}, args...)...)
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE user_sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL`, id); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
