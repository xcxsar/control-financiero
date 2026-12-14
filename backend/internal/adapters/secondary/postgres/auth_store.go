package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

// AuthRepository implementa los puertos de persistencia necesarios para
// autenticación, rotación de refresh tokens, revocación y límites de intentos.
type AuthRepository struct {
	db *sql.DB
}

// NewAuthRepository crea un AuthRepository respaldado por *sql.DB.
func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

const selectUserCols = `
	SELECT id_usuario, numero_socio, nombre_completo, correo, password_hash, rol::text, cuota_mensual_base, activo, fecha_registro
	FROM usuarios`

func scanUser(row interface{ Scan(dest ...any) error }) (domain.User, error) {
	var (
		u           domain.User
		numeroSocio sql.NullString
		rol         string
	)
	err := row.Scan(
		&u.ID,
		&numeroSocio,
		&u.NombreCompleto,
		&u.Correo,
		&u.PasswordHash,
		&rol,
		&u.CuotaMensualBase,
		&u.Activo,
		&u.FechaRegistro,
	)
	if err != nil {
		return domain.User{}, err
	}
	if numeroSocio.Valid {
		v := numeroSocio.String
		u.NumeroSocio = &v
	}
	u.Rol = domain.Role(rol)
	return u, nil
}

// GetUserByEmail busca un usuario por correo electrónico normalizado.
func (r *AuthRepository) GetUserByEmail(ctx context.Context, correo string) (domain.User, error) {
	row := r.db.QueryRowContext(ctx, selectUserCols+` WHERE LOWER(correo) = LOWER($1)`, correo)
	return scanUser(row)
}

// GetUserByMemberNumber busca un usuario por número de socio.
func (r *AuthRepository) GetUserByMemberNumber(ctx context.Context, numeroSocio string) (domain.User, error) {
	row := r.db.QueryRowContext(ctx, selectUserCols+` WHERE numero_socio = $1`, numeroSocio)
	return scanUser(row)
}

// GetUserByID busca un usuario por su id_usuario.
func (r *AuthRepository) GetUserByID(ctx context.Context, id int32) (domain.User, error) {
	row := r.db.QueryRowContext(ctx, selectUserCols+` WHERE id_usuario = $1`, id)
	return scanUser(row)
}

// EnsureAdmin crea el usuario administrador inicial si no existe un usuario con
// ese correo. Devuelve true si fue creado, false si ya existía.
func (r *AuthRepository) EnsureAdmin(ctx context.Context, nombre, correo, passwordHash string) (bool, error) {
	const q = `
		INSERT INTO usuarios (numero_socio, nombre_completo, correo, password_hash, rol, cuota_mensual_base, activo)
		VALUES (NULL, $1, LOWER($2), $3, 'ADMIN', $4, TRUE)
		ON CONFLICT (correo) DO NOTHING
		RETURNING id_usuario`
	var id int32
	err := r.db.QueryRowContext(ctx, q, nombre, correo, passwordHash, decimal.Zero).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("postgres: crear admin inicial: %w", err)
	}
	return true, nil
}

// --- TokenStore ---

// InsertRefreshToken guarda un refresh token nuevo y devuelve el registro creado.
func (r *AuthRepository) InsertRefreshToken(ctx context.Context, userID int32, tokenHash string, familyID uuid.UUID, expiresAt time.Time) (domain.RefreshToken, error) {
	const q = `
		INSERT INTO refresh_tokens (id_usuario, token_hash, family_id, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, id_usuario, token_hash, family_id, replaced_by, revoked, revoked_at, expires_at, created_at`
	return scanRefreshToken(r.db.QueryRowContext(ctx, q, userID, tokenHash, familyID, expiresAt))
}

// GetRefreshTokenByHash recupera un refresh token por su hash SHA-256.
func (r *AuthRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	const q = `
		SELECT id, id_usuario, token_hash, family_id, replaced_by, revoked, revoked_at, expires_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1`
	return scanRefreshToken(r.db.QueryRowContext(ctx, q, tokenHash))
}

func scanRefreshToken(row interface{ Scan(dest ...any) error }) (domain.RefreshToken, error) {
	var (
		t          domain.RefreshToken
		replacedBy uuid.NullUUID
		revokedAt  sql.NullTime
	)
	err := row.Scan(
		&t.ID,
		&t.UserID,
		&t.TokenHash,
		&t.FamilyID,
		&replacedBy,
		&t.Revoked,
		&revokedAt,
		&t.ExpiresAt,
		&t.CreatedAt,
	)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	if replacedBy.Valid {
		v := replacedBy.UUID
		t.ReplacedBy = &v
	}
	if revokedAt.Valid {
		v := revokedAt.Time
		t.RevokedAt = &v
	}
	return t, nil
}

// RevokeRefreshToken revoca un refresh token vigente de forma atómica.
func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) (int64, error) {
	const q = `
		UPDATE refresh_tokens
		SET revoked = TRUE, revoked_at = NOW()
		WHERE token_hash = $1 AND revoked = FALSE`
	res, err := r.db.ExecContext(ctx, q, tokenHash)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// SetRefreshTokenReplacedBy registra la cadena de rotación del token.
func (r *AuthRepository) SetRefreshTokenReplacedBy(ctx context.Context, id uuid.UUID, replacedBy uuid.UUID) error {
	const q = `UPDATE refresh_tokens SET replaced_by = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, q, id, replacedBy)
	return err
}

// RevokeRefreshTokenFamily revoca todos los tokens activos de una familia.
func (r *AuthRepository) RevokeRefreshTokenFamily(ctx context.Context, familyID uuid.UUID) error {
	const q = `
		UPDATE refresh_tokens
		SET revoked = TRUE, revoked_at = NOW()
		WHERE family_id = $1 AND revoked = FALSE`
	_, err := r.db.ExecContext(ctx, q, familyID)
	return err
}

// RevokeAllRefreshTokensByUser revoca todos los refresh tokens activos de un usuario.
func (r *AuthRepository) RevokeAllRefreshTokensByUser(ctx context.Context, userID int32) error {
	const q = `
		UPDATE refresh_tokens
		SET revoked = TRUE, revoked_at = NOW()
		WHERE id_usuario = $1 AND revoked = FALSE`
	_, err := r.db.ExecContext(ctx, q, userID)
	return err
}

// --- RevocationStore ---

// RevokeAccessToken inserta el jti en la denylist hasta su expiración.
func (r *AuthRepository) RevokeAccessToken(ctx context.Context, jti uuid.UUID, userID int32, expiresAt time.Time) error {
	const q = `
		INSERT INTO revoked_access_tokens (jti, id_usuario, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (jti) DO NOTHING`
	_, err := r.db.ExecContext(ctx, q, jti, userID, expiresAt)
	return err
}

// IsAccessTokenRevoked consulta si un jti está en la denylist.
func (r *AuthRepository) IsAccessTokenRevoked(ctx context.Context, jti uuid.UUID) (bool, error) {
	const q = `SELECT EXISTS (SELECT 1 FROM revoked_access_tokens WHERE jti = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, q, jti).Scan(&exists)
	return exists, err
}

// RevokeAllUserAccessTokens registra un corte global NOW() para el usuario.
func (r *AuthRepository) RevokeAllUserAccessTokens(ctx context.Context, userID int32) error {
	const q = `
		INSERT INTO user_access_revocations (id_usuario, revoked_before)
		VALUES ($1, NOW())
		ON CONFLICT (id_usuario) DO UPDATE SET revoked_before = EXCLUDED.revoked_before`
	_, err := r.db.ExecContext(ctx, q, userID)
	return err
}

// GetUserAccessState devuelve si el usuario está activo y su corte global.
func (r *AuthRepository) GetUserAccessState(ctx context.Context, userID int32) (domain.UserAccessState, error) {
	const q = `
		SELECT u.activo, r.revoked_before
		FROM usuarios u
		LEFT JOIN user_access_revocations r ON r.id_usuario = u.id_usuario
		WHERE u.id_usuario = $1`
	var (
		activo bool
		cut    sql.NullTime
	)
	if err := r.db.QueryRowContext(ctx, q, userID).Scan(&activo, &cut); err != nil {
		return domain.UserAccessState{}, err
	}
	state := domain.UserAccessState{Activo: activo}
	if cut.Valid {
		t := cut.Time
		state.RevokedBefore = &t
	}
	return state, nil
}

// PurgeExpiredRevokedTokens elimina registros expirados de la denylist.
func (r *AuthRepository) PurgeExpiredRevokedTokens(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM revoked_access_tokens WHERE expires_at < NOW()`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// --- PasswordChangeTx ---

// ChangePassword actualiza password_hash y revoca todas las sesiones del usuario
// dentro de una transacción ACID.
func (r *AuthRepository) ChangePassword(ctx context.Context, userID int32, newHash string) (time.Time, error) {
	var cut time.Time
	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE usuarios SET password_hash = $2 WHERE id_usuario = $1`, userID, newHash)
		if err != nil {
			return fmt.Errorf("postgres: actualizar password: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return domain.ErrNotFound
		}

		const cutQ = `
			INSERT INTO user_access_revocations (id_usuario, revoked_before)
			VALUES ($1, NOW())
			ON CONFLICT (id_usuario) DO UPDATE SET revoked_before = EXCLUDED.revoked_before
			RETURNING revoked_before`
		if err := tx.QueryRowContext(ctx, cutQ, userID).Scan(&cut); err != nil {
			return fmt.Errorf("postgres: registrar corte global: %w", err)
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE refresh_tokens
			SET revoked = TRUE, revoked_at = NOW()
			WHERE id_usuario = $1 AND revoked = FALSE`, userID); err != nil {
			return fmt.Errorf("postgres: revocar refresh tokens: %w", err)
		}
		return nil
	})
	return cut, err
}

// --- LoginAttemptStore & PasswordAttemptStore ---

// InsertLoginAttempt reserva un intento de login antes de validar la contraseña.
func (r *AuthRepository) InsertLoginAttempt(ctx context.Context, accountKey, ip string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO login_attempts (account_key, ip) VALUES ($1, $2) RETURNING id`,
		accountKey, ip,
	).Scan(&id)
	return id, err
}

// CountRecentLoginAttempts cuenta fallos recientes en los últimos 15 minutos.
func (r *AuthRepository) CountRecentLoginAttempts(ctx context.Context, accountKey, ip string, excludeID uuid.UUID) (ports.RecentLoginAttempts, error) {
	const q = `
		SELECT
			COUNT(*) FILTER (WHERE account_key = $1 AND ip = $2 AND cleared_at IS NULL)::int,
			COALESCE(MIN(created_at) FILTER (WHERE account_key = $1 AND ip = $2 AND cleared_at IS NULL), NOW())::timestamptz,
			COUNT(*) FILTER (WHERE account_key = $1 AND cleared_at IS NULL)::int,
			COALESCE(MIN(created_at) FILTER (WHERE account_key = $1 AND cleared_at IS NULL), NOW())::timestamptz,
			COUNT(*) FILTER (WHERE ip = $2)::int,
			COALESCE(MIN(created_at) FILTER (WHERE ip = $2), NOW())::timestamptz
		FROM login_attempts
		WHERE created_at > NOW() - INTERVAL '15 minutes'
		  AND (account_key = $1 OR ip = $2)
		  AND id <> $3`
	var out ports.RecentLoginAttempts
	err := r.db.QueryRowContext(ctx, q, accountKey, ip, excludeID).Scan(
		&out.PairAttempts,
		&out.PairOldest,
		&out.AccountAttempts,
		&out.AccountOldest,
		&out.IPAttempts,
		&out.IPOldest,
	)
	return out, err
}

// DeleteLoginAttempt elimina un intento reservado que no correspondió a un fallo.
func (r *AuthRepository) DeleteLoginAttempt(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM login_attempts WHERE id = $1`, id)
	return err
}

// ClearLoginAttempts marca como limpiados los intentos previos de la cuenta.
func (r *AuthRepository) ClearLoginAttempts(ctx context.Context, accountKey string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE login_attempts SET cleared_at = NOW() WHERE account_key = $1 AND cleared_at IS NULL`, accountKey)
	return err
}

// PurgeOldLoginAttempts elimina intentos expirados (>15 min).
func (r *AuthRepository) PurgeOldLoginAttempts(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM login_attempts WHERE created_at < NOW() - INTERVAL '15 minutes'`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// CountRecentPasswordAttempts cuenta intentos fallidos de cambio de contraseña en 1 hora.
func (r *AuthRepository) CountRecentPasswordAttempts(ctx context.Context, userID int32) (ports.RecentAttempts, error) {
	const q = `
		SELECT
			COUNT(*)::int,
			COALESCE(MIN(created_at), NOW())::timestamptz
		FROM password_attempts
		WHERE id_usuario = $1 AND created_at > NOW() - INTERVAL '1 hour'`
	var out ports.RecentAttempts
	err := r.db.QueryRowContext(ctx, q, userID).Scan(&out.Attempts, &out.Oldest)
	return out, err
}

// InsertPasswordAttempt registra una contraseña actual incorrecta.
func (r *AuthRepository) InsertPasswordAttempt(ctx context.Context, userID int32) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO password_attempts (id_usuario) VALUES ($1)`, userID)
	return err
}
