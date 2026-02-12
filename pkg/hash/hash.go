package hash

import "golang.org/x/crypto/bcrypt"

// HashPassword membuat hash dari password asli
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14) // 14 = cost
    if err != nil {
        return "", err
    }
    return string(bytes), nil
}

// CheckPasswordHash membandingkan password asli dengan hash
func CheckPasswordHash(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
