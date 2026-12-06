package application

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// hashear genera una sal aleatoria y devuelve "sal:hash" en hexadecimal.
// La contraseña nunca se guarda en texto plano.
// (Para un sistema real se usaría bcrypt o argon2, que son paquetes de terceros.)
func hashear(password string) (string, error) {
	sal := make([]byte, 16)
	if _, err := rand.Read(sal); err != nil {
		return "", errors.New("no se pudo generar la sal de seguridad")
	}
	h := sha256.Sum256(append(sal, []byte(password)...))
	return hex.EncodeToString(sal) + ":" + hex.EncodeToString(h[:]), nil
}
