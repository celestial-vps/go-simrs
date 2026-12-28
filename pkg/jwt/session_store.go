package jwt

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrSessionNotFound berarti sesi tidak ada di Redis (logout, kedaluwarsa, atau token sudah dirotasi).
var ErrSessionNotFound = errors.New("sesi tidak ditemukan")

// ErrRefreshMismatch berarti hash refresh token tidak cocok (indikasi token lama dipakai ulang).
var ErrRefreshMismatch = errors.New("refresh token tidak cocok dengan sesi")

// Session adalah metadata sesi aktif yang disimpan di Redis.
type Session struct {
	SessionID   string    `json:"session_id"`
	UserID      int64     `json:"user_id"`
	Username    string    `json:"username"`
	RoleID      int64     `json:"role_id"`
	RoleCode    string    `json:"role_code"`
	Permissions []string  `json:"permissions"`
	RefreshHash string    `json:"refresh_hash"`
	IP          string    `json:"ip"`
	UserAgent   string    `json:"user_agent"`
	CreatedAt   time.Time `json:"created_at"`
}

// SessionStore menyimpan sesi di Redis dengan key session:<user_id>:<jti>.
type SessionStore struct {
	rdb *redis.Client
}

// NewSessionStore membuat SessionStore.
func NewSessionStore(rdb *redis.Client) *SessionStore { return &SessionStore{rdb: rdb} }

// Key membentuk key Redis sesi.
func Key(userID int64, sessionID string) string {
	return fmt.Sprintf("session:%d:%s", userID, sessionID)
}

// HashToken menghasilkan SHA-256 hex dari token; hanya hash yang disimpan, bukan token asli.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Save menyimpan sesi dengan TTL = masa berlaku refresh token.
func (s *SessionStore) Save(ctx context.Context, sess Session, refreshToken string, ttl time.Duration) error {
	sess.RefreshHash = HashToken(refreshToken)
	if sess.CreatedAt.IsZero() {
		sess.CreatedAt = time.Now()
	}
	raw, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, Key(sess.UserID, sess.SessionID), raw, ttl).Err()
}

// Get mengambil sesi; ErrSessionNotFound jika tidak ada.
func (s *SessionStore) Get(ctx context.Context, userID int64, sessionID string) (*Session, error) {
	raw, err := s.rdb.Get(ctx, Key(userID, sessionID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	var sess Session
	if err := json.Unmarshal(raw, &sess); err != nil {
		return nil, err
	}
	return &sess, nil
}

// VerifyRefresh membandingkan hash refresh token dengan yang tersimpan (constant time).
func (s *SessionStore) VerifyRefresh(sess *Session, refreshToken string) error {
	if subtle.ConstantTimeCompare([]byte(sess.RefreshHash), []byte(HashToken(refreshToken))) != 1 {
		return ErrRefreshMismatch
	}
	return nil
}

// Rotate menghapus sesi lama dan menyimpan sesi baru secara atomik (MULTI/EXEC).
func (s *SessionStore) Rotate(ctx context.Context, oldUserID int64, oldSessionID string, newSess Session, newRefreshToken string, ttl time.Duration) error {
	newSess.RefreshHash = HashToken(newRefreshToken)
	newSess.CreatedAt = time.Now()
	raw, err := json.Marshal(newSess)
	if err != nil {
		return err
	}
	pipe := s.rdb.TxPipeline()
	pipe.Del(ctx, Key(oldUserID, oldSessionID))
	pipe.Set(ctx, Key(newSess.UserID, newSess.SessionID), raw, ttl)
	_, err = pipe.Exec(ctx)
	return err
}

// Delete menghapus satu sesi (logout).
func (s *SessionStore) Delete(ctx context.Context, userID int64, sessionID string) error {
	return s.rdb.Del(ctx, Key(userID, sessionID)).Err()
}

// DeleteAllForUser menghapus semua sesi seorang user (reset password, nonaktif, deteksi reuse refresh token).
func (s *SessionStore) DeleteAllForUser(ctx context.Context, userID int64) (int, error) {
	return s.scanDelete(ctx, fmt.Sprintf("session:%d:*", userID))
}

func (s *SessionStore) scanDelete(ctx context.Context, pattern string) (int, error) {
	var cursor uint64
	total := 0
	for {
		keys, next, err := s.rdb.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return total, err
		}
		if len(keys) > 0 {
			n, err := s.rdb.Del(ctx, keys...).Result()
			if err != nil {
				return total, err
			}
			total += int(n)
		}
		cursor = next
		if cursor == 0 {
			return total, nil
		}
	}
}

// UpdatePermissions memperbarui daftar permission di semua sesi aktif milik user
// (dipanggil setelah perubahan role/permission agar berlaku tanpa login ulang). TTL sesi dipertahankan.
func (s *SessionStore) UpdatePermissions(ctx context.Context, userID int64, roleID int64, roleCode string, perms []string) error {
	var cursor uint64
	pattern := fmt.Sprintf("session:%d:*", userID)
	for {
		keys, next, err := s.rdb.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return err
		}
		for _, key := range keys {
			raw, err := s.rdb.Get(ctx, key).Bytes()
			if errors.Is(err, redis.Nil) {
				continue
			}
			if err != nil {
				return err
			}
			var sess Session
			if err := json.Unmarshal(raw, &sess); err != nil {
				continue
			}
			sess.Permissions = perms
			sess.RoleID = roleID
			sess.RoleCode = roleCode
			updated, err := json.Marshal(sess)
			if err != nil {
				return err
			}
			// KEEPTTL menjaga sisa masa berlaku sesi.
			if err := s.rdb.SetArgs(ctx, key, updated, redis.SetArgs{KeepTTL: true, Mode: "XX"}).Err(); err != nil && !errors.Is(err, redis.Nil) {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}

// ListForUser mengembalikan sesi aktif milik user (untuk layar "perangkat aktif").
func (s *SessionStore) ListForUser(ctx context.Context, userID int64) ([]Session, error) {
	var (
		cursor uint64
		out    []Session
	)
	pattern := fmt.Sprintf("session:%d:*", userID)
	for {
		keys, next, err := s.rdb.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			raw, err := s.rdb.Get(ctx, key).Bytes()
			if err != nil {
				continue
			}
			var sess Session
			if json.Unmarshal(raw, &sess) == nil {
				sess.RefreshHash = ""
				out = append(out, sess)
			}
		}
		cursor = next
		if cursor == 0 {
			return out, nil
		}
	}
}
