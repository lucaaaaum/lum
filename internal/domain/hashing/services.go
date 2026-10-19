package hashing

type HashService interface {
	Hash(password string) (string, error)
	Verify(hash, password string) (bool, error)
}
