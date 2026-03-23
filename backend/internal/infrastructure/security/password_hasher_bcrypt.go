package security
package security

import "golang.org/x/crypto/bcrypt"


















}	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(raw))func (h *BcryptHasher) Compare(hash, raw string) error {}	return string(hash), nil	}		return "", err	if err != nil {	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)func (h *BcryptHasher) Hash(raw string) (string, error) {}	return &BcryptHasher{}func NewBcryptHasher() *BcryptHasher {type BcryptHasher struct{}