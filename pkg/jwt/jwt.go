// Package jwt membuat dan memverifikasi Access/Refresh Token serta menyimpan sesi di Redis.
package jwt

import (
	"errors"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Jenis token.
const (
	TypeAccess  = "access"
	TypeRefresh = "refresh"
)

// Error yang dikembalikan manager.
var (
	ErrInvalidToken = errors.New("token tidak valid")
	ErrExpiredToken = errors.New("token kedaluwarsa")
	ErrWrongType    = errors.New("jenis token salah")
)

// Claims adalah payload JWT. ID (jti) = session_id dan dipakai bersama pada Access & Refresh Token.
type Claims struct {
	UserID   int64  `json:"uid"`
	Username string `json:"usr"`
	RoleID   int64  `json:"rid"`
	RoleCode string `json:"rol"`
	Type     string `json:"typ"`
	jwtlib.RegisteredClaims
}

// SessionID mengembalikan jti.
func (c *Claims) SessionID() string { return c.ID }

// Config berisi pengaturan manager.
type Config struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	Issuer        string
}

// Manager membuat & memverifikasi token (HS256).
type Manager struct {
	cfg Config
}

// NewManager membuat Manager; secret minimal 32 karakter.
func NewManager(cfg Config) (*Manager, error) {
	if len(cfg.AccessSecret) < 32 || len(cfg.RefreshSecret) < 32 {
		return nil, errors.New("JWT secret minimal 32 karakter")
	}
	if cfg.AccessSecret == cfg.RefreshSecret {
		return nil, errors.New("JWT access dan refresh secret harus berbeda")
	}
	if cfg.AccessTTL <= 0 {
		cfg.AccessTTL = 15 * time.Minute
	}
	if cfg.RefreshTTL <= 0 {
		cfg.RefreshTTL = 7 * 24 * time.Hour
	}
	if cfg.Issuer == "" {
		cfg.Issuer = "simrs"
	}
	return &Manager{cfg: cfg}, nil
}

// AccessTTL dan RefreshTTL dipakai penyimpan sesi untuk TTL Redis.
func (m *Manager) AccessTTL() time.Duration  { return m.cfg.AccessTTL }
func (m *Manager) RefreshTTL() time.Duration { return m.cfg.RefreshTTL }

// TokenPair adalah pasangan token hasil login/refresh.
type TokenPair struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	TokenType        string    `json:"token_type"`
	AccessExpiresAt  time.Time `json:"access_expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
	SessionID        string    `json:"-"`
}

// Subject adalah identitas pemilik token.
type Subject struct {
	UserID   int64
	Username string
	RoleID   int64
	RoleCode string
}

// NewSessionID membuat jti baru.
func NewSessionID() string { return uuid.NewString() }

// GeneratePair membuat Access + Refresh Token dengan session_id (jti) yang sama.
func (m *Manager) GeneratePair(sub Subject, sessionID string) (*TokenPair, error) {
	now := time.Now()
	accessExp := now.Add(m.cfg.AccessTTL)
	refreshExp := now.Add(m.cfg.RefreshTTL)

	access, err := m.sign(sub, sessionID, TypeAccess, now, accessExp, m.cfg.AccessSecret)
	if err != nil {
		return nil, err
	}
	refresh, err := m.sign(sub, sessionID, TypeRefresh, now, refreshExp, m.cfg.RefreshSecret)
	if err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken:      access,
		RefreshToken:     refresh,
		TokenType:        "Bearer",
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		SessionID:        sessionID,
	}, nil
}

func (m *Manager) sign(sub Subject, sessionID, typ string, now, exp time.Time, secret string) (string, error) {
	claims := Claims{
		UserID:   sub.UserID,
		Username: sub.Username,
		RoleID:   sub.RoleID,
		RoleCode: sub.RoleCode,
		Type:     typ,
		RegisteredClaims: jwtlib.RegisteredClaims{
			ID:        sessionID,
			Subject:   fmt.Sprintf("%d", sub.UserID),
			Issuer:    m.cfg.Issuer,
			IssuedAt:  jwtlib.NewNumericDate(now),
			NotBefore: jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(exp),
		},
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseAccess memverifikasi signature + masa berlaku Access Token.
func (m *Manager) ParseAccess(token string) (*Claims, error) {
	return m.parse(token, TypeAccess, m.cfg.AccessSecret)
}

// ParseRefresh memverifikasi signature + masa berlaku Refresh Token.
func (m *Manager) ParseRefresh(token string) (*Claims, error) {
	return m.parse(token, TypeRefresh, m.cfg.RefreshSecret)
}

func (m *Manager) parse(token, wantType, secret string) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwtlib.ParseWithClaims(token, claims, func(t *jwtlib.Token) (any, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok || t.Method.Alg() != "HS256" {
			return nil, fmt.Errorf("metode signing tidak didukung: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	}, jwtlib.WithIssuer(m.cfg.Issuer), jwtlib.WithExpirationRequired())
	if err != nil {
		if errors.Is(err, jwtlib.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}
	if !parsed.Valid || claims.ID == "" || claims.UserID <= 0 {
		return nil, ErrInvalidToken
	}
	if claims.Type != wantType {
		return nil, ErrWrongType
	}
	return claims, nil
}
