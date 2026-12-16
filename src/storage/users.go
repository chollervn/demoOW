package storage

import "context"

type User struct {
	ID    string
	Name  string
	Email string
	Role  string
}

type Credentials struct {
	UserID       string
	PasswordSalt []byte
	PasswordHash []byte
}

func (s *Store) CreateDemoUser(ctx context.Context, email string, salt, hash []byte) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO users (email, name, user_role, password_salt, password_hash)
		VALUES ($1, 'Demo User', 'user', $2, $3)
		ON CONFLICT (email) DO NOTHING`, email, salt, hash)
	return err
}

func (s *Store) CredentialsByEmail(ctx context.Context, email string) (Credentials, error) {
	var credentials Credentials
	err := s.db.QueryRow(ctx, `
		SELECT id::text, password_salt, password_hash
		FROM users
		WHERE email = $1`, email).Scan(
		&credentials.UserID, &credentials.PasswordSalt, &credentials.PasswordHash,
	)
	return credentials, err
}
