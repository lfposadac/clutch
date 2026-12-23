package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Puertos de autenticación.
type (
	PasswordHasher interface {
		Hash(password string) (string, error)
		// Verify compara en tiempo constante. Con encoded vacío también tarda
		// lo mismo: así un correo inexistente no se distingue por tiempo.
		Verify(password, encoded string) bool
	}
	TokenIssuer interface {
		Issue(userID string, now time.Time) (token string, expires time.Time, err error)
	}
	Users interface {
		Create(ctx context.Context, u domain.User, passwordHash string) (domain.User, error)
		ByEmail(ctx context.Context, email string) (domain.User, string, error)
		ByID(ctx context.Context, id string) (domain.User, error)
	}
	// RefreshTokens guarda solo el hash de cada refresh token.
	RefreshTokens interface {
		Save(ctx context.Context, t RefreshToken) error
		// Use marca el token como usado y devuelve su registro. Si ya estaba
		// usado o revocado, devuelve ErrSessionReused con el registro.
		Use(ctx context.Context, hash string, now time.Time) (RefreshToken, error)
		RevokeFamily(ctx context.Context, familyID string, now time.Time) error
	}
)

type RefreshToken struct {
	Hash      string
	UserID    string
	FamilyID  string
	ExpiresAt time.Time
}

type Session struct {
	AccessToken  string    `json:"access_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
}

type Auth struct {
	Users      Users
	Refresh    RefreshTokens
	Hasher     PasswordHasher
	Tokens     TokenIssuer
	Now        func() time.Time
	RefreshTTL time.Duration
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// session emite un access token y un refresh token nuevo en la familia dada.
func (a *Auth) session(ctx context.Context, userID, familyID string) (Session, error) {
	now := a.Now()
	access, exp, err := a.Tokens.Issue(userID, now)
	if err != nil {
		return Session{}, err
	}
	refresh, err := randomToken()
	if err != nil {
		return Session{}, err
	}
	if familyID == "" {
		if familyID, err = randomToken(); err != nil {
			return Session{}, err
		}
	}
	if err := a.Refresh.Save(ctx, RefreshToken{Hash: hashToken(refresh), UserID: userID, FamilyID: familyID, ExpiresAt: now.Add(a.RefreshTTL)}); err != nil {
		return Session{}, err
	}
	return Session{AccessToken: access, ExpiresAt: exp, RefreshToken: refresh, TokenType: "Bearer"}, nil
}

type RegisterInput struct {
	Email    string `json:"email"`
	Handle   string `json:"handle"`
	Password string `json:"password"`
}

func (a *Auth) Register(ctx context.Context, in RegisterInput) (Session, error) {
	in.Email = domain.NormalizeEmail(in.Email)
	if err := errors.Join(domain.ValidateEmail(in.Email), domain.ValidateHandle(in.Handle),
		domain.ValidatePassword(in.Password, in.Email, in.Handle)); err != nil {
		return Session{}, err
	}
	hash, err := a.Hasher.Hash(in.Password)
	if err != nil {
		return Session{}, err
	}
	u, err := a.Users.Create(ctx, domain.User{Email: in.Email, Handle: in.Handle}, hash)
	if err != nil {
		return Session{}, err
	}
	return a.session(ctx, u.ID, "")
}

func (a *Auth) Login(ctx context.Context, email, password string) (Session, error) {
	u, hash, err := a.Users.ByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Session{}, err
	}
	// Se verifica siempre (con hash vacío si no existe) para no revelar por tiempo qué correos tienen cuenta.
	if !a.Hasher.Verify(password, hash) || err != nil {
		return Session{}, ErrUnauthorized
	}
	return a.session(ctx, u.ID, "")
}

// Rotate cambia un refresh token por uno nuevo de la misma familia. Si alguien
// presenta un token ya usado, se asume robo y se revoca toda la familia.
func (a *Auth) Rotate(ctx context.Context, refresh string) (Session, error) {
	now := a.Now()
	t, err := a.Refresh.Use(ctx, hashToken(refresh), now)
	switch {
	case errors.Is(err, ErrSessionReused):
		if rerr := a.Refresh.RevokeFamily(ctx, t.FamilyID, now); rerr != nil {
			return Session{}, rerr
		}
		return Session{}, ErrUnauthorized
	case errors.Is(err, ErrNotFound):
		return Session{}, ErrUnauthorized
	case err != nil:
		return Session{}, err
	}
	if now.After(t.ExpiresAt) {
		return Session{}, ErrUnauthorized
	}
	return a.session(ctx, t.UserID, t.FamilyID)
}

// Logout revoca la familia del refresh token. Es idempotente.
func (a *Auth) Logout(ctx context.Context, refresh string) error {
	now := a.Now()
	t, err := a.Refresh.Use(ctx, hashToken(refresh), now)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil && !errors.Is(err, ErrSessionReused) {
		return err
	}
	return a.Refresh.RevokeFamily(ctx, t.FamilyID, now)
}

func (a *Auth) Me(ctx context.Context, userID string) (domain.User, error) {
	return a.Users.ByID(ctx, userID)
}
