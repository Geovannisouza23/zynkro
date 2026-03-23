package services

type PasswordHasher interface {
	Hash(raw string) (string, error)
	Compare(hash, raw string) error
}
