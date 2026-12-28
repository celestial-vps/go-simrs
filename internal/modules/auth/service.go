package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/jwt"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

const (
	maxFailedLogins = 5
	lockDuration    = 15 * time.Minute
	bcryptCost      = 10
)

// dummyHash dipakai agar waktu respons login tetap sama saat username tidak ditemukan.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("simrs-dummy-password"), bcryptCost)

// ClientInfo berisi data klien untuk audit & metadata sesi.
type ClientInfo struct {
	IP        string
	UserAgent string
	RequestID string
}

// Service adalah logika bisnis autentikasi.
type Service interface {
	Login(ctx context.Context, req LoginRequest, client ClientInfo) (*AuthResponse, error)
	Refresh(ctx context.Context, req RefreshRequest, client ClientInfo) (*AuthResponse, error)
	Logout(ctx context.Context, userID int64, sessionID string, client ClientInfo) error
	Profile(ctx context.Context, userID int64) (*ProfileResponse, error)
	Menus(ctx context.Context, userID int64) ([]MenuNode, error)
	ChangePassword(ctx context.Context, userID int64, sessionID string, req ChangePasswordRequest, client ClientInfo) error
}

type service struct {
	repo     Repository
	jwt      *jwt.Manager
	sessions *jwt.SessionStore
}

// NewService membuat Service.
func NewService(repo Repository, manager *jwt.Manager, sessions *jwt.SessionStore) Service {
	return &service{repo: repo, jwt: manager, sessions: sessions}
}

func (s *service) Login(ctx context.Context, req LoginRequest, client ClientInfo) (*AuthResponse, error) {
	invalid := response.NewError(http.StatusUnauthorized, "Username atau password salah")

	user, err := s.repo.FindByUsername(ctx, strings.TrimSpace(req.Username))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			s.audit(ctx, nil, req.Username, "", "LOGIN_FAILED", client, http.StatusUnauthorized)
			return nil, invalid
		}
		return nil, err
	}

	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		s.audit(ctx, &user.ID, user.Username, user.Role.Code, "LOGIN_LOCKED", client, http.StatusLocked)
		return nil, response.NewError(http.StatusLocked,
			fmt.Sprintf("Akun terkunci sementara hingga %s", user.LockedUntil.Local().Format("15:04")))
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		count := user.FailedLoginCount + 1
		var lockUntil *time.Time
		if count >= maxFailedLogins {
			t := time.Now().Add(lockDuration)
			lockUntil = &t
			count = 0
		}
		if e := s.repo.RecordLoginFailure(ctx, user.ID, count, lockUntil); e != nil {
			return nil, e
		}
		s.audit(ctx, &user.ID, user.Username, user.Role.Code, "LOGIN_FAILED", client, http.StatusUnauthorized)
		return nil, invalid
	}

	if !user.IsActive || !user.Role.IsActive {
		return nil, response.NewError(http.StatusForbidden, "Akun atau role Anda tidak aktif")
	}

	perms, err := s.repo.EffectivePermissions(ctx, user.ID, user.RoleID)
	if err != nil {
		return nil, err
	}

	sessionID := jwt.NewSessionID()
	pair, err := s.jwt.GeneratePair(jwt.Subject{UserID: user.ID, Username: user.Username, RoleID: user.RoleID, RoleCode: user.Role.Code}, sessionID)
	if err != nil {
		return nil, err
	}
	sess := jwt.Session{
		SessionID: sessionID, UserID: user.ID, Username: user.Username,
		RoleID: user.RoleID, RoleCode: user.Role.Code, Permissions: perms,
		IP: client.IP, UserAgent: client.UserAgent,
	}
	if err := s.sessions.Save(ctx, sess, pair.RefreshToken, s.jwt.RefreshTTL()); err != nil {
		return nil, fmt.Errorf("gagal menyimpan sesi: %w", err)
	}
	if err := s.repo.RecordLoginSuccess(ctx, user.ID, client.IP); err != nil {
		return nil, err
	}
	s.audit(ctx, &user.ID, user.Username, user.Role.Code, "LOGIN", client, http.StatusOK)

	return buildAuthResponse(pair, user, perms), nil
}

func (s *service) Refresh(ctx context.Context, req RefreshRequest, client ClientInfo) (*AuthResponse, error) {
	unauthorized := response.NewError(http.StatusUnauthorized, "Refresh token tidak valid atau sesi telah berakhir")

	claims, err := s.jwt.ParseRefresh(req.RefreshToken)
	if err != nil {
		return nil, unauthorized
	}
	sess, err := s.sessions.Get(ctx, claims.UserID, claims.SessionID())
	if err != nil {
		if errors.Is(err, jwt.ErrSessionNotFound) {
			return nil, unauthorized
		}
		return nil, err
	}
	if err := s.sessions.VerifyRefresh(sess, req.RefreshToken); err != nil {
		// Refresh token sah tetapi bukan yang terakhir diterbitkan: indikasi pemakaian ulang. Cabut sesi ini.
		_ = s.sessions.Delete(ctx, claims.UserID, claims.SessionID())
		s.audit(ctx, &claims.UserID, claims.Username, claims.RoleCode, "REFRESH_REUSE", client, http.StatusUnauthorized)
		return nil, unauthorized
	}

	user, err := s.repo.FindByID(ctx, claims.UserID)
	if err != nil {
		_ = s.sessions.Delete(ctx, claims.UserID, claims.SessionID())
		return nil, unauthorized
	}
	if !user.IsActive || !user.Role.IsActive {
		_ = s.sessions.Delete(ctx, claims.UserID, claims.SessionID())
		return nil, response.NewError(http.StatusForbidden, "Akun atau role Anda tidak aktif")
	}
	perms, err := s.repo.EffectivePermissions(ctx, user.ID, user.RoleID)
	if err != nil {
		return nil, err
	}

	// Rotasi: sesi lama dihapus, pasangan token baru dengan jti baru disimpan atomik.
	newSessionID := jwt.NewSessionID()
	pair, err := s.jwt.GeneratePair(jwt.Subject{UserID: user.ID, Username: user.Username, RoleID: user.RoleID, RoleCode: user.Role.Code}, newSessionID)
	if err != nil {
		return nil, err
	}
	newSess := jwt.Session{
		SessionID: newSessionID, UserID: user.ID, Username: user.Username,
		RoleID: user.RoleID, RoleCode: user.Role.Code, Permissions: perms,
		IP: client.IP, UserAgent: client.UserAgent,
	}
	if err := s.sessions.Rotate(ctx, claims.UserID, claims.SessionID(), newSess, pair.RefreshToken, s.jwt.RefreshTTL()); err != nil {
		return nil, fmt.Errorf("gagal merotasi sesi: %w", err)
	}
	return buildAuthResponse(pair, user, perms), nil
}

func (s *service) Logout(ctx context.Context, userID int64, sessionID string, client ClientInfo) error {
	if err := s.sessions.Delete(ctx, userID, sessionID); err != nil {
		return err
	}
	username, role := "", ""
	if u, err := s.repo.FindByID(ctx, userID); err == nil {
		username, role = u.Username, u.Role.Code
	}
	s.audit(ctx, &userID, username, role, "LOGOUT", client, http.StatusOK)
	return nil
}

func (s *service) Profile(ctx context.Context, userID int64) (*ProfileResponse, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.ErrNotFound
		}
		return nil, err
	}
	perms, err := s.repo.EffectivePermissions(ctx, user.ID, user.RoleID)
	if err != nil {
		return nil, err
	}
	p := buildProfile(user, perms)
	return &p, nil
}

func (s *service) Menus(ctx context.Context, userID int64) ([]MenuNode, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	perms, err := s.repo.EffectivePermissions(ctx, user.ID, user.RoleID)
	if err != nil {
		return nil, err
	}
	menus, err := s.repo.ListActiveMenus(ctx)
	if err != nil {
		return nil, err
	}
	return buildMenuTree(menus, perms), nil
}

func (s *service) ChangePassword(ctx context.Context, userID int64, sessionID string, req ChangePasswordRequest, client ClientInfo) error {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)) != nil {
		return response.Unprocessable("Password saat ini salah", map[string]string{"current_password": "Password saat ini salah"})
	}
	if err := ValidatePasswordPolicy(req.NewPassword); err != nil {
		return response.Unprocessable(err.Error(), map[string]string{"new_password": err.Error()})
	}
	if req.NewPassword == req.CurrentPassword {
		return response.Unprocessable("Password baru harus berbeda", map[string]string{"new_password": "Password baru harus berbeda"})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcryptCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	// Sesi lain dicabut; sesi saat ini dipertahankan.
	if all, err := s.sessions.ListForUser(ctx, userID); err == nil {
		for _, sess := range all {
			if sess.SessionID != sessionID {
				_ = s.sessions.Delete(ctx, userID, sess.SessionID)
			}
		}
	}
	s.audit(ctx, &userID, user.Username, user.Role.Code, "CHANGE_PASSWORD", client, http.StatusOK)
	return nil
}

// ValidatePasswordPolicy: minimal 8 karakter, memuat huruf besar, huruf kecil, dan angka.
func ValidatePasswordPolicy(pw string) error {
	if len(pw) < 8 {
		return errors.New("Password minimal 8 karakter")
	}
	var upper, lower, digit bool
	for _, r := range pw {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		}
	}
	if !upper || !lower || !digit {
		return errors.New("Password harus memuat huruf besar, huruf kecil, dan angka")
	}
	return nil
}

func (s *service) audit(ctx context.Context, userID *int64, username, role, action string, client ClientInfo, status int) {
	entry := &middleware.AuditLog{
		UserID: userID, Username: truncate(username, 60), RoleCode: role, Action: action,
		Module: "auth", TableRef: "users", HTTPMethod: http.MethodPost, Path: "/api/v1/auth",
		StatusCode: status, IPAddress: client.IP, UserAgent: truncate(client.UserAgent, 300),
		RequestID: client.RequestID, CreatedAt: time.Now(),
	}
	if userID != nil {
		entry.RecordID = fmt.Sprintf("%d", *userID)
	}
	// Audit tidak boleh menggagalkan proses autentikasi.
	_ = s.repo.WriteAudit(context.WithoutCancel(ctx), entry)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func buildProfile(user *User, perms []string) ProfileResponse {
	if perms == nil {
		perms = []string{}
	}
	return ProfileResponse{
		ID: user.ID, Username: user.Username, FullName: user.FullName, Email: user.Email, EmployeeID: user.EmployeeID,
		Role:               RoleInfo{ID: user.Role.ID, Code: user.Role.Code, Name: user.Role.Name},
		Permissions:        perms,
		MustChangePassword: user.MustChangePassword,
	}
}

func buildAuthResponse(pair *jwt.TokenPair, user *User, perms []string) *AuthResponse {
	return &AuthResponse{
		AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken, TokenType: pair.TokenType,
		AccessExpiresAt: pair.AccessExpiresAt, RefreshExpiresAt: pair.RefreshExpiresAt,
		User: buildProfile(user, perms),
	}
}

// buildMenuTree membentuk pohon menu; node tampil bila user punya permission-nya,
// dan menu induk hanya tampil jika memiliki minimal satu anak yang tampil.
func buildMenuTree(menus []Menu, perms []string) []MenuNode {
	permSet := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		permSet[p] = struct{}{}
	}
	allowed := func(m Menu) bool {
		if m.PermissionCode == nil || *m.PermissionCode == "" {
			return true
		}
		_, ok := permSet[*m.PermissionCode]
		return ok
	}

	children := map[int64][]Menu{}
	var roots []Menu
	for _, m := range menus {
		if m.ParentID == nil {
			roots = append(roots, m)
		} else {
			children[*m.ParentID] = append(children[*m.ParentID], m)
		}
	}

	var tree []MenuNode
	for _, root := range roots {
		node := MenuNode{ID: root.ID, Code: root.Code, Title: root.Title, Icon: root.Icon, Path: root.Path}
		for _, ch := range children[root.ID] {
			if allowed(ch) {
				node.Children = append(node.Children, MenuNode{ID: ch.ID, Code: ch.Code, Title: ch.Title, Icon: ch.Icon, Path: ch.Path})
			}
		}
		hasChildren := len(children[root.ID]) > 0
		switch {
		case hasChildren && len(node.Children) == 0:
			continue // induk tanpa anak yang boleh diakses disembunyikan
		case !hasChildren && !allowed(root):
			continue
		}
		tree = append(tree, node)
	}
	return tree
}
