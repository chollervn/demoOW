package storage

import "context"

func (s *Store) CreateToken(ctx context.Context, digest []byte, userID string, expiresIn int) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO tokens (token_digest, user_id, expires_at)
		VALUES ($1, $2::text::uuid, now() + $3::integer * interval '1 second')`,
		digest, userID, expiresIn,
	)
	return err
}

func (s *Store) UserByToken(ctx context.Context, digest []byte) (User, bool, error) {
	var user User
	var expired bool
	err := s.db.QueryRow(ctx, `
		SELECT users.id::text, users.name, users.email, users.user_role, tokens.expires_at <= now()
		FROM tokens
		JOIN users ON users.id = tokens.user_id
		WHERE tokens.token_digest = $1`, digest).Scan(&user.ID, &user.Name, &user.Email, &user.Role, &expired)
	return user, expired, err
}

func (s *Store) DeleteToken(ctx context.Context, digest []byte) error {
	_, err := s.db.Exec(ctx, "DELETE FROM tokens WHERE token_digest = $1", digest)
	return err
}
