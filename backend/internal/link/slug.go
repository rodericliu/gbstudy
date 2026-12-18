package link

import (
	"crypto/rand"
	"math/big"
)

const autoSlugLen = 7
const autoSlugChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func RandomSlug() (string, error) {
	b := make([]byte, autoSlugLen)
	max := big.NewInt(int64(len(autoSlugChars)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = autoSlugChars[n.Int64()]
	}
	return string(b), nil
}