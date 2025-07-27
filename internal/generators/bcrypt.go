package generators

import "golang.org/x/crypto/bcrypt"

func GenerateBcrypt(input string) (*string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(input), 10)
	if err != nil {
		return nil, err
	}
	hashedStr := string(hashed)
	return &hashedStr, nil
}

func CompareBcrypt(hash string, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return err
	}
	return nil
}
