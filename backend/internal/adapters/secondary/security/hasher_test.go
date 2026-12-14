package security

import "testing"

func TestHasherHashAndSeedCompatibility(t *testing.T) {
	h := NewHasher(DefaultBcryptCost)

	const seedHash = "$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe"
	if err := h.Compare(seedHash, []byte("Password123!")); err != nil {
		t.Fatalf("el hash del seed no coincide con Password123!: %v", err)
	}
	if err := h.Compare(seedHash, []byte("Incorrecta")); err == nil {
		t.Fatal("se esperaba error con contraseña incorrecta")
	}

	// Verificar generación y comparación con coste mínimo en test rápido
	fast := NewHasher(4)
	hashed, err := fast.Hash([]byte("MiClave#2026"))
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if err := fast.Compare(hashed, []byte("MiClave#2026")); err != nil {
		t.Fatalf("Compare tras Hash: %v", err)
	}
}
