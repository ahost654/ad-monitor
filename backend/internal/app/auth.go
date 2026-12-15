package app

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"

	"adtrafficmonitor/internal/netpolicy"
	"adtrafficmonitor/internal/secret"
)

const userSelect = `id, email, display_name, role, status, email_verified_at, totp_enabled, created_at`

func scanUser(row pgx.Row) (User, error) {
	var user User
	err := row.Scan(&user.ID, &user.Email, &user.DisplayName, &user.Role, &user.Status, &user.EmailVerifiedAt, &user.TOTPEnabled, &user.CreatedAt)
	return user, err
}

// Register creates a pending customer and queues a verification email.
func (s *Service) Register(ctx context.Context, email, password, name, ip string) (User, error) {
	if err := s.allow(ctx, "register:ip:"+s.ipHash(ip), 10, time.Hour); err != nil {
		return User{}, err
	}
	email = netpolicy.NormalizeEmail(email)
	if err := netpolicy.ValidateEmail(email); err != nil {
		return User{}, fail(422, "invalid_email", err.Error())
	}
	if err := netpolicy.ValidatePassword(password); err != nil {
		return User{}, fail(422, "invalid_password", err.Error())
	}
	name = strings.TrimSpace(name)
	if len(name) > 80 {
		return User{}, fail(422, "invalid_name", "Name must be 80 characters or fewer")
	}
	hash, err := secret.HashPassword(password)
	if err != nil {
		return User{}, err
	}
	var user User
	err = s.tx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, display_name, role, status)
			VALUES ($1, $2, $3, 'customer', 'pending')
			RETURNING `+userSelect, email, hash, name)
		var scanErr error
		user, scanErr = scanUser(row)
		if scanErr != nil {
			return scanErr
		}
		if _, err := tx.Exec(ctx, `INSERT INTO user_security_settings (user_id) VALUES ($1)`, user.ID); err != nil {
			return err
		}
		raw, digest, err := secret.Token(32)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO email_verification_tokens (user_id, token_hash, expires_at)
			VALUES ($1, $2, now() + interval '24 hours')`, user.ID, digest); err != nil {
			return err
		}
		body := fmt.Sprintf("Confirm your email:\n\n%s/verify-email?token=%s\n\nThis link expires in 24 hours.\n", s.cfg.AppURL, raw)
		return s.queueEmail(ctx, tx, email, "Verify your email", body)
	})
	if isUnique(err) {
		return User{}, fail(409, "email_taken", "An account with that email already exists")
	}
	if err != nil {
		return User{}, err
	}
	_ = s.audit(ctx, s.pool, &user.ID, "auth.register", "user", user.ID.String(), s.ipHash(ip), nil)
	return user, nil
}

// VerifyEmail activates a pending account.
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	digest := secret.HashToken(token)
	var userID uuid.UUID
	err := s.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE email_verification_tokens
			SET used_at = now()
			WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
			RETURNING user_id`, digest).Scan(&userID)
		if err != nil {
			return fail(400, "invalid_token", "This verification link is invalid or expired")
		}
		_, err = tx.Exec(ctx, `
			UPDATE users SET status = 'active', email_verified_at = now(), updated_at = now()
			WHERE id = $1 AND status <> 'suspended'`, userID)
		return err
	})
	if err != nil {
		return err
	}
	return s.audit(ctx, s.pool, &userID, "auth.verify_email", "user", userID.String(), "", nil)
}

// Login checks the password, optional TOTP, and creates a session.
func (s *Service) Login(ctx context.Context, email, password, code, userAgent, ip string) (Session, error) {
	email = netpolicy.NormalizeEmail(email)
	limit := s.settingInt(ctx, "login_rate_limit", 10)
	if err := s.allow(ctx, "login:ip:"+s.ipHash(ip), limit, time.Minute); err != nil {
		return Session{}, err
	}
	if err := s.allow(ctx, "login:email:"+email, limit, time.Minute); err != nil {
		return Session{}, err
	}
	var user User
	var passwordHash string
	err := s.pool.QueryRow(ctx, `SELECT `+userSelect+`, password_hash FROM users WHERE email = $1`, email).
		Scan(&user.ID, &user.Email, &user.DisplayName, &user.Role, &user.Status, &user.EmailVerifiedAt, &user.TOTPEnabled, &user.CreatedAt, &passwordHash)
	if err != nil || !secret.VerifyPassword(password, passwordHash) {
		_ = s.audit(ctx, s.pool, nil, "auth.login_failed", "user", email, s.ipHash(ip), nil)
		return Session{}, fail(401, "invalid_credentials", "Email or password is incorrect")
	}
	if user.Status == "suspended" {
		return Session{}, fail(403, "account_suspended", "This account is suspended")
	}
	if user.EmailVerifiedAt == nil {
		return Session{}, fail(403, "email_unverified", "Verify your email before signing in")
	}
	if user.TOTPEnabled {
		if code == "" {
			return Session{}, fail(401, "totp_required", "Enter the authentication code")
		}
		if err := s.checkTOTP(ctx, user.ID, code); err != nil {
			return Session{}, fail(401, "invalid_credentials", "Email or password is incorrect")
		}
	}
	session, err := s.startSession(ctx, user, userAgent, ip)
	if err != nil {
		return Session{}, err
	}
	_ = s.audit(ctx, s.pool, &user.ID, "auth.login", "user", user.ID.String(), s.ipHash(ip), nil)
	return session, nil
}

func (s *Service) startSession(ctx context.Context, user User, userAgent, ip string) (Session, error) {
	token, tokenHash, err := secret.Token(32)
	if err != nil {
		return Session{}, err
	}
	csrf, csrfHash, err := secret.Token(32)
	if err != nil {
		return Session{}, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, csrf_hash, user_agent, ip_hash, expires_at, absolute_expires_at)
		VALUES ($1, $2, $3, $4, $5, now() + interval '24 hours', now() + interval '7 days')`,
		user.ID, tokenHash, csrfHash, trim(userAgent, 300), s.ipHash(ip))
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, CSRF: csrf, User: user}, nil
}

// UserFromSession loads the account for a session cookie.
func (s *Service) UserFromSession(ctx context.Context, token string) (User, string, error) {
	if token == "" {
		return User{}, "", fail(401, "unauthenticated", "Sign in to continue")
	}
	var user User
	var csrfHash string
	var sessionID uuid.UUID
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.display_name, u.role, u.status, u.email_verified_at, u.totp_enabled, u.created_at, sess.csrf_hash, sess.id
		FROM sessions sess
		JOIN users u ON u.id = sess.user_id
		WHERE sess.token_hash = $1 AND sess.revoked_at IS NULL AND sess.expires_at > now() AND sess.absolute_expires_at > now()`,
		secret.HashToken(token)).Scan(&user.ID, &user.Email, &user.DisplayName, &user.Role, &user.Status, &user.EmailVerifiedAt, &user.TOTPEnabled, &user.CreatedAt, &csrfHash, &sessionID)
	if err != nil {
		return User{}, "", fail(401, "unauthenticated", "Sign in to continue")
	}
	if user.Status == "suspended" {
		return User{}, "", fail(403, "account_suspended", "This account is suspended")
	}
	_, _ = s.pool.Exec(ctx, `
		UPDATE sessions
		SET expires_at = LEAST(now() + interval '24 hours', absolute_expires_at)
		WHERE id = $1 AND expires_at < now() + interval '12 hours'`, sessionID)
	return user, csrfHash, nil
}

// CheckCSRF compares the header token with the session hash.
func CheckCSRF(header, csrfHash string) error {
	if header == "" || secret.HashToken(header) != csrfHash {
		return fail(403, "csrf", "Refresh the page and try again")
	}
	return nil
}

// ResendVerification queues a new email verification link for a pending account.
func (s *Service) ResendVerification(ctx context.Context, email, ip string) error {
	email = netpolicy.NormalizeEmail(email)
	if err := s.allow(ctx, "resend:ip:"+s.ipHash(ip), 5, time.Hour); err != nil {
		return err
	}
	if err := s.allow(ctx, "resend:email:"+email, 3, time.Hour); err != nil {
		return err
	}
	var userID uuid.UUID
	var status string
	var verified *time.Time
	err := s.pool.QueryRow(ctx, `SELECT id, status, email_verified_at FROM users WHERE email = $1`, email).Scan(&userID, &status, &verified)
	if err != nil || status == "suspended" || verified != nil {
		return nil
	}
	raw, digest, err := secret.Token(32)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO email_verification_tokens (user_id, token_hash, expires_at)
			VALUES ($1, $2, now() + interval '24 hours')`, userID, digest); err != nil {
			return err
		}
		body := fmt.Sprintf("Confirm your email:\n\n%s/verify-email?token=%s\n\nThis link expires in 24 hours.\n", s.cfg.AppURL, raw)
		return s.queueEmail(ctx, tx, email, "Verify your email", body)
	})
}

// RefreshSession extends the sliding session window up to the absolute deadline.
func (s *Service) RefreshSession(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE sessions
		SET expires_at = LEAST(now() + interval '24 hours', absolute_expires_at)
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now() AND absolute_expires_at > now()`,
		secret.HashToken(token))
	return err
}

// SubmitContact queues a public contact message to the configured support address.
func (s *Service) SubmitContact(ctx context.Context, name, email, subject, message, ip string) error {
	email = netpolicy.NormalizeEmail(email)
	if err := netpolicy.ValidateEmail(email); err != nil {
		return fail(422, "invalid_email", err.Error())
	}
	name = strings.TrimSpace(name)
	subject = strings.TrimSpace(subject)
	message = strings.TrimSpace(message)
	if name == "" || len(name) > 100 || subject == "" || len(subject) > 150 || message == "" || len(message) > 4000 {
		return fail(422, "invalid_contact", "Enter your name, subject, and message")
	}
	if err := s.allow(ctx, "contact:ip:"+s.ipHash(ip), 5, time.Hour); err != nil {
		return err
	}
	support := s.settingString(ctx, "support_email", "support@example.com")
	body := fmt.Sprintf("From: %s <%s>\nSubject: %s\n\n%s\n", name, email, subject, message)
	return s.tx(ctx, func(tx pgx.Tx) error {
		return s.queueEmail(ctx, tx, support, "[Contact] "+subject, body)
	})
}

// Logout revokes the current session.
func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`, secret.HashToken(token))
	return err
}

// ForgotPassword always returns success so accounts cannot be enumerated.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	email = netpolicy.NormalizeEmail(email)
	if err := s.allow(ctx, "forgot:"+email, 5, time.Hour); err != nil {
		return err
	}
	var userID uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1 AND status <> 'suspended'`, email).Scan(&userID)
	if err != nil {
		return nil
	}
	raw, digest, err := secret.Token(32)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
			VALUES ($1, $2, now() + interval '1 hour')`, userID, digest); err != nil {
			return err
		}
		body := fmt.Sprintf("Reset your password:\n\n%s/reset-password?token=%s\n\nThis link expires in one hour.\n", s.cfg.AppURL, raw)
		return s.queueEmail(ctx, tx, email, "Reset your password", body)
	})
}

// ResetPassword consumes a reset token.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if err := netpolicy.ValidatePassword(password); err != nil {
		return fail(422, "invalid_password", err.Error())
	}
	hash, err := secret.HashPassword(password)
	if err != nil {
		return err
	}
	var userID uuid.UUID
	err = s.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE password_reset_tokens SET used_at = now()
			WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
			RETURNING user_id`, secret.HashToken(token)).Scan(&userID)
		if err != nil {
			return fail(400, "invalid_token", "This reset link is invalid or expired")
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, userID, hash); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
		return err
	})
	if err != nil {
		return err
	}
	return s.audit(ctx, s.pool, &userID, "auth.password_reset", "user", userID.String(), "", nil)
}

// ChangePassword updates the signed-in user's password.
func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, current, next string) error {
	if err := netpolicy.ValidatePassword(next); err != nil {
		return fail(422, "invalid_password", err.Error())
	}
	var hash string
	if err := s.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		return err
	}
	if !secret.VerifyPassword(current, hash) {
		return fail(401, "invalid_credentials", "Current password is incorrect")
	}
	nextHash, err := secret.HashPassword(next)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, userID, nextHash)
	return err
}

// BeginTOTP stores a pending secret and returns the otpauth URL.
func (s *Service) BeginTOTP(ctx context.Context, user User) (string, string, error) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "Ad Traffic Monitor", AccountName: user.Email})
	if err != nil {
		return "", "", err
	}
	enc, err := secret.Encrypt(s.cfg.EncryptionKey, []byte(key.Secret()))
	if err != nil {
		return "", "", err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE user_security_settings SET totp_pending_encrypted = $2, updated_at = now() WHERE user_id = $1`, user.ID, enc)
	return key.Secret(), key.URL(), err
}

// ConfirmTOTP enables two-factor authentication and returns recovery codes.
func (s *Service) ConfirmTOTP(ctx context.Context, user User, code string) ([]string, error) {
	var pending *string
	if err := s.pool.QueryRow(ctx, `SELECT totp_pending_encrypted FROM user_security_settings WHERE user_id = $1`, user.ID).Scan(&pending); err != nil || pending == nil {
		return nil, fail(400, "totp_missing", "Start two-factor setup again")
	}
	raw, err := secret.Decrypt(s.cfg.EncryptionKey, *pending)
	if err != nil || !totp.Validate(code, string(raw)) {
		return nil, fail(401, "invalid_code", "The authentication code is incorrect")
	}
	codes := make([]string, 8)
	hashes := make([]string, 8)
	for i := range codes {
		buf := make([]byte, 5)
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		codes[i] = hex.EncodeToString(buf)
		hashes[i] = secret.HashToken(codes[i])
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE user_security_settings
		SET totp_secret_encrypted = totp_pending_encrypted, totp_pending_encrypted = NULL,
		    recovery_code_hashes = $2, updated_at = now()
		WHERE user_id = $1`, user.ID, hashes)
	if err != nil {
		return nil, err
	}
	_, err = s.pool.Exec(ctx, `UPDATE users SET totp_enabled = true, updated_at = now() WHERE id = $1`, user.ID)
	return codes, err
}

// DisableTOTP removes two-factor authentication for a customer.
func (s *Service) DisableTOTP(ctx context.Context, user User, password, code string) error {
	if user.Role == "administrator" && s.cfg.Production() {
		return fail(403, "totp_required", "Administrator two-factor authentication cannot be disabled in production")
	}
	var hash string
	if err := s.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, user.ID).Scan(&hash); err != nil {
		return err
	}
	if !secret.VerifyPassword(password, hash) {
		return fail(401, "invalid_credentials", "Current password is incorrect")
	}
	if err := s.checkTOTP(ctx, user.ID, code); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE user_security_settings
		SET totp_secret_encrypted = NULL, totp_pending_encrypted = NULL, recovery_code_hashes = '{}', updated_at = now()
		WHERE user_id = $1`, user.ID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `UPDATE users SET totp_enabled = false, updated_at = now() WHERE id = $1`, user.ID)
	return err
}

func (s *Service) checkTOTP(ctx context.Context, userID uuid.UUID, code string) error {
	var enc *string
	var hashes []string
	err := s.pool.QueryRow(ctx, `SELECT totp_secret_encrypted, recovery_code_hashes FROM user_security_settings WHERE user_id = $1`, userID).Scan(&enc, &hashes)
	if err != nil || enc == nil {
		return fail(401, "invalid_code", "The authentication code is incorrect")
	}
	raw, err := secret.Decrypt(s.cfg.EncryptionKey, *enc)
	if err != nil {
		return err
	}
	if totp.Validate(strings.TrimSpace(code), string(raw)) {
		return nil
	}
	digest := secret.HashToken(strings.TrimSpace(code))
	next := make([]string, 0, len(hashes))
	found := false
	for _, hash := range hashes {
		if !found && hash == digest {
			found = true
			continue
		}
		next = append(next, hash)
	}
	if !found {
		return fail(401, "invalid_code", "The authentication code is incorrect")
	}
	_, err = s.pool.Exec(ctx, `UPDATE user_security_settings SET recovery_code_hashes = $2, updated_at = now() WHERE user_id = $1`, userID, next)
	return err
}

// BootstrapAdmin creates the first verified administrator.
func (s *Service) BootstrapAdmin(ctx context.Context, email, password, name string) (User, error) {
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'administrator'`).Scan(&count); err != nil {
		return User{}, err
	}
	if count > 0 {
		return User{}, fail(409, "admin_exists", "An administrator already exists")
	}
	email = netpolicy.NormalizeEmail(email)
	if err := netpolicy.ValidateEmail(email); err != nil {
		return User{}, fail(422, "invalid_email", err.Error())
	}
	if err := netpolicy.ValidatePassword(password); err != nil {
		return User{}, fail(422, "invalid_password", err.Error())
	}
	hash, err := secret.HashPassword(password)
	if err != nil {
		return User{}, err
	}
	var user User
	err = s.tx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, display_name, role, status, email_verified_at)
			VALUES ($1, $2, $3, 'administrator', 'active', now())
			RETURNING `+userSelect, email, hash, strings.TrimSpace(name))
		var scanErr error
		user, scanErr = scanUser(row)
		if scanErr != nil {
			return scanErr
		}
		_, err := tx.Exec(ctx, `INSERT INTO user_security_settings (user_id) VALUES ($1)`, user.ID)
		return err
	})
	if err != nil {
		return User{}, err
	}
	_ = s.audit(ctx, s.pool, &user.ID, "auth.bootstrap_admin", "user", user.ID.String(), "", nil)
	return user, nil
}

func (s *Service) queueEmail(ctx context.Context, db q, to, subject, body string) error {
	var id uuid.UUID
	if err := db.QueryRow(ctx, `
		INSERT INTO email_outbox (to_email, subject, body_text) VALUES ($1, $2, $3) RETURNING id`,
		to, subject, body).Scan(&id); err != nil {
		return err
	}
	go s.deliverEmail(context.Background(), id, to, subject, body)
	return nil
}

func (s *Service) deliverEmail(ctx context.Context, id uuid.UUID, to, subject, body string) {
	if s.cfg.SMTPHost == "" {
		return
	}
	err := sendSMTPMessage(ctx, s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPUsername, s.cfg.SMTPPassword, s.cfg.SMTPFrom, to, subject, body)
	if err != nil {
		_, _ = s.pool.Exec(context.Background(), `UPDATE email_outbox SET last_error = $2 WHERE id = $1`, id, trim(err.Error(), 300))
		return
	}
	_, _ = s.pool.Exec(context.Background(), `UPDATE email_outbox SET sent_at = now(), last_error = '' WHERE id = $1`, id)
}

func sendSMTPMessage(ctx context.Context, host string, port int, username, password, from, to, subject, body string) error {
	addr := fmt.Sprintf("%s:%d", host, port)
	domain := "localhost"
	if at := strings.LastIndex(from, "@"); at >= 0 && at+1 < len(from) {
		domain = strings.TrimSpace(strings.TrimSuffix(from[at+1:], ">"))
	}
	msg := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		fmt.Sprintf("Message-ID: <%s@%s>", uuid.NewString(), domain),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	dialer := net.Dialer{Timeout: 5 * time.Second}
	var conn net.Conn
	var err error
	if port == 465 {
		tlsDialer := tls.Dialer{
			NetDialer: &dialer,
			Config:    &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12},
		}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer client.Close()

	isLoopbackHost := host == "127.0.0.1" || host == "localhost" || host == "::1" || host == "mailpit"
	if port != 465 && !isLoopbackHost {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
				return err
			}
		}
	}
	if username != "" {
		if err = client.Auth(smtp.PlainAuth("", username, password, host)); err != nil {
			return err
		}
	}
	if err = client.Mail(from); err != nil {
		return err
	}
	if err = client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err = writer.Write([]byte(msg)); err != nil {
		_ = writer.Close()
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

func (s *Service) ipHash(ip string) string {
	if ip == "" {
		return ""
	}
	return secret.DailyIPHash(ip, time.Now().UTC().Format("2006-01-02"), s.cfg.EncryptionKey)
}

func trim(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

// RetryEmail sends outbox rows that have not been delivered.
func (s *Service) RetryEmail(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `
		SELECT id, to_email, subject, body_text FROM email_outbox
		WHERE sent_at IS NULL AND created_at > now() - interval '2 days'
		ORDER BY created_at LIMIT 20`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type item struct {
		id      uuid.UUID
		to, sub string
		body    string
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.to, &it.sub, &it.body); err != nil {
			return err
		}
		items = append(items, it)
	}
	for _, it := range items {
		s.deliverEmail(ctx, it.id, it.to, it.sub, it.body)
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM email_outbox WHERE created_at < now() - interval '7 days'`)
	return err
}
