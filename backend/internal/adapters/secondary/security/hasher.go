// Package security contiene los adaptadores criptográficos (bcrypt y JWT).
package security

import "golang.org/x/crypto/bcrypt"

// DefaultBcryptCost es el coste usado para los hashes de contraseñas.
const DefaultBcryptCost = 12

// Hasher encapsula el hashing seguro de contraseñas con bcrypt.
type Hasher struct {
	cost int
}

// NewHasher crea un Hasher. Si cost <= 0 usa DefaultBcryptCost.
func NewHasher(cost int) *Hasher {
	if cost <= 0 {
		cost = DefaultBcryptCost
	}
	return &Hasher{cost: cost}
}

// Hash devuelve el hash bcrypt de la contraseña en texto plano.
func (h *Hasher) Hash(plain []byte) (string, error) {
	b, err := bcrypt.GenerateFromPassword(plain, h.cost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Compare verifica la contraseña contra su hash bcrypt en tiempo constante.
func (h *Hasher) Compare(hash string, plain []byte) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), plain)
}
