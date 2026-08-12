package postgres

import (
	"context"
	"errors"
	"fmt"

	domainUser "github.com/betta-labs/bettagate/internal/domain/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domainUser.User, error) {
	if id == "" {
		return nil, errors.New("user: empty id")
	}
	query := `
		SELECT id, email, COALESCE(name, ''), COALESCE(avatar_url, ''), global_role, status, created_at, updated_at
		FROM users
		WHERE id = $1::uuid
	`
	var u domainUser.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.Name, &u.AvatarURL, &u.GlobalRole, &u.Status, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("user: get by id failed: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domainUser.User, error) {
	if email == "" {
		return nil, errors.New("user: empty email")
	}
	query := `
		SELECT id, email, COALESCE(name, ''), COALESCE(avatar_url, ''), global_role, status, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var u domainUser.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Name, &u.AvatarURL, &u.GlobalRole, &u.Status, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("user: get by email failed: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) UpsertUser(ctx context.Context, email, name, avatarURL string) (*domainUser.User, error) {
	return r.UpsertUserWithRole(ctx, email, name, avatarURL, "admin")
}

// UpsertUserWithRole creates or updates a user with an explicit global role.
// SSO callers may configure the default role (e.g. "user") to enable
// org-scoped access instead of platform-admin by default.
func (r *UserRepository) UpsertUserWithRole(ctx context.Context, email, name, avatarURL, role string) (*domainUser.User, error) {
	if role == "" {
		role = "admin"
	}
	query := `
		INSERT INTO users (email, name, avatar_url, global_role, status)
		VALUES ($1, $2, $3, $4, 'active')
		ON CONFLICT (email) DO UPDATE SET
			name = EXCLUDED.name,
			avatar_url = EXCLUDED.avatar_url,
			updated_at = NOW()
		RETURNING id, email, COALESCE(name, ''), COALESCE(avatar_url, ''), global_role, status, created_at, updated_at
	`
	var u domainUser.User
	err := r.pool.QueryRow(ctx, query, email, name, avatarURL, role).Scan(
		&u.ID, &u.Email, &u.Name, &u.AvatarURL, &u.GlobalRole, &u.Status, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("user: upsert user failed: %w", err)
	}
	return &u, nil
}

// ListOrgIDs returns the organization IDs the user is a member of.
func (r *UserRepository) ListOrgIDs(ctx context.Context, userID string) ([]string, error) {
	if userID == "" {
		return nil, errors.New("user: empty id")
	}
	query := `
		SELECT organization_id::text
		FROM user_organizations
		WHERE user_id = $1::uuid
		ORDER BY created_at
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("user: list org ids failed: %w", err)
	}
	defer rows.Close()

	var orgIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("user: scan org id failed: %w", err)
		}
		orgIDs = append(orgIDs, id)
	}
	return orgIDs, nil
}

// AddOrgMembership grants a user access to an organization.
func (r *UserRepository) AddOrgMembership(ctx context.Context, userID, orgID, role string) error {
	if userID == "" || orgID == "" {
		return errors.New("user: user_id and organization_id are required")
	}
	if role == "" {
		role = "member"
	}
	query := `
		INSERT INTO user_organizations (user_id, organization_id, role)
		VALUES ($1::uuid, $2::uuid, $3)
		ON CONFLICT (user_id, organization_id) DO UPDATE SET role = EXCLUDED.role
	`
	if _, err := r.pool.Exec(ctx, query, userID, orgID, role); err != nil {
		return fmt.Errorf("user: add org membership failed: %w", err)
	}
	return nil
}

func (r *UserRepository) UpsertOAuthIdentity(ctx context.Context, userID, provider, providerUserID, providerEmail string) error {
	query := `
		INSERT INTO oauth_identities (user_id, provider, provider_user_id, provider_email)
		VALUES ($1::uuid, $2, $3, $4)
		ON CONFLICT (provider, provider_user_id) DO UPDATE SET
			provider_email = EXCLUDED.provider_email
	`
	_, err := r.pool.Exec(ctx, query, userID, provider, providerUserID, providerEmail)
	if err != nil {
		return fmt.Errorf("user: upsert oauth identity failed: %w", err)
	}
	return nil
}
