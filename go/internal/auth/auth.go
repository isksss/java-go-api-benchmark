// Package auth は JWT（HS256）の発行・検証と、認可の判定を持つ（docs/03_API共通仕様.md）。
package auth

import (
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	RoleAdmin    = "ADMIN"
	RoleOperator = "OPERATOR"
	RoleViewer   = "VIEWER"

	issuer   = "swms"
	tokenTTL = 3600
)

// Principal は JWT から取り出した利用者。
type Principal struct {
	UserID int64
	Role   string
	Whs    []int64
}

// CanAccessWarehouse は倉庫スコープの判定。ADMIN は全倉庫を扱える。
func (p *Principal) CanAccessWarehouse(id int64) bool {
	if p.Role == RoleAdmin {
		return true
	}
	return slices.Contains(p.Whs, id)
}

// CanWrite は入荷・移動・出荷の更新系を実行できるか。
func (p *Principal) CanWrite() bool { return p.Role == RoleAdmin || p.Role == RoleOperator }

// IsAdmin は商品マスタの登録・更新を実行できるか。
func (p *Principal) IsAdmin() bool { return p.Role == RoleAdmin }

// claims はこの順番で JSON に出す。
type claims struct {
	Iss  string  `json:"iss"`
	Sub  string  `json:"sub"`
	Role string  `json:"role"`
	Whs  []int64 `json:"whs"`
	Iat  int64   `json:"iat"`
	Exp  int64   `json:"exp"`
}

func (c *claims) GetExpirationTime() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(time.Unix(c.Exp, 0)), nil
}
func (c *claims) GetIssuedAt() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(time.Unix(c.Iat, 0)), nil
}
func (c *claims) GetNotBefore() (*jwt.NumericDate, error) { return nil, nil }
func (c *claims) GetIssuer() (string, error)              { return c.Iss, nil }
func (c *claims) GetSubject() (string, error)             { return c.Sub, nil }
func (c *claims) GetAudience() (jwt.ClaimStrings, error)  { return nil, nil }

// JWT は署名鍵を持つ。
type JWT struct {
	secret []byte
	parser *jwt.Parser
}

func NewJWT(secret string) *JWT {
	return &JWT{
		secret: []byte(secret),
		// exp の判定は Verify で自分で行う（猶予なし・現在時刻より後であること）
		parser: jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}), jwt.WithoutClaimsValidation()),
	}
}

// Issue はトークンを発行する。ADMIN の whs は空配列。
func (j *JWT) Issue(userID int64, role string, whs []int64, now time.Time) (string, error) {
	if role == RoleAdmin || whs == nil {
		whs = []int64{}
	}
	iat := now.Unix()
	c := &claims{Iss: issuer, Sub: strconv.FormatInt(userID, 10), Role: role, Whs: whs, Iat: iat, Exp: iat + tokenTTL}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(j.secret)
}

var errInvalid = errors.New("invalid token")

// Verify はトークンを検証して利用者を返す。失敗の理由は区別しない。
func (j *JWT) Verify(token string, now time.Time) (*Principal, error) {
	c := &claims{}
	t, err := j.parser.ParseWithClaims(token, c, func(*jwt.Token) (any, error) { return j.secret, nil })
	if err != nil || !t.Valid {
		return nil, errInvalid
	}
	if c.Iss != issuer || c.Exp <= now.Unix() {
		return nil, errInvalid
	}
	switch c.Role {
	case RoleAdmin, RoleOperator, RoleViewer:
	default:
		return nil, errInvalid
	}
	uid, err := strconv.ParseInt(c.Sub, 10, 64)
	if err != nil {
		return nil, errInvalid
	}
	return &Principal{UserID: uid, Role: c.Role, Whs: c.Whs}, nil
}

// CheckPassword は bcrypt のハッシュとパスワードを比べる。
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// ExpiresIn はトークンの有効秒数。
const ExpiresIn = tokenTTL
