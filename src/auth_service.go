package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"

	"demogo/src/RESTObjects"
	"demogo/src/storage"
	"golang.org/x/crypto/argon2"
)

const (
	accessTokenLifetimeSeconds = 3600
	passwordSaltSize           = 16
	passwordHashSize           = 32
)

type AuthService struct {
	store *storage.Store
}

func (a *AuthService) seedDemoUser(ctx context.Context, email, password string) error {
	email = normalizeEmail(email)
	if email == "" || password == "" {
		return errors.New("DEMO_USER_EMAIL and DEMO_USER_PASSWORD must be set")
	}

	var salt [passwordSaltSize]byte
	rand.Read(salt[:])
	return a.store.CreateDemoUser(ctx, email, salt[:], hashPassword(password, salt[:]))
}

func (a *AuthService) Login(ctx context.Context, userID, password string) (restobjects.WebTokenResult, error) {
	email := normalizeEmail(userID)
	credentials, err := a.store.CredentialsByEmail(ctx, email)
	if errors.Is(err, storage.ErrNotFound) {
		// Do the same password-hashing work for an unknown email.
		var dummySalt [passwordSaltSize]byte
		hashPassword(password, dummySalt[:])
		return restobjects.WebTokenResult{}, restobjects.ErrInvalidCredentials
	}
	if err != nil {
		return restobjects.WebTokenResult{}, err
	}

	candidate := hashPassword(password, credentials.PasswordSalt)
	if subtle.ConstantTimeCompare(candidate, credentials.PasswordHash) != 1 {
		return restobjects.WebTokenResult{}, restobjects.ErrInvalidCredentials
	}

	var randomToken [32]byte
	rand.Read(randomToken[:])
	token := hex.EncodeToString(randomToken[:])
	digest := sha256.Sum256([]byte(token))
	if err := a.store.CreateToken(ctx, digest[:], credentials.UserID, accessTokenLifetimeSeconds); err != nil {
		return restobjects.WebTokenResult{}, err
	}
	return restobjects.WebTokenResult{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   accessTokenLifetimeSeconds,
		Username:    email,
	}, nil
}

func (a *AuthService) Me(ctx context.Context, token string) (restobjects.UserInfo, error) {
	digest := sha256.Sum256([]byte(token))
	user, expired, err := a.store.UserByToken(ctx, digest[:])
	if errors.Is(err, storage.ErrNotFound) {
		return restobjects.UserInfo{}, restobjects.ErrInvalidToken
	}
	if err != nil {
		return restobjects.UserInfo{}, err
	}
	if expired {
		return restobjects.UserInfo{}, restobjects.ErrExpiredToken
	}

	return restobjects.UserInfo{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		UserRole: user.Role,
	}, nil
}

func (a *AuthService) Logout(ctx context.Context, token string) error {
	digest := sha256.Sum256([]byte(token))
	return a.store.DeleteToken(ctx, digest[:])
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func hashPassword(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, passwordHashSize)
}
