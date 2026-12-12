package utils

import "crypto/rand"

func RandomIdGenerator(n int) (string, error) {
	b := make([]byte, n)
	charset := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	} else {
		for i := range b {
			b[i] = charset[b[i]&63]
		}
	}
	return string(b), nil
}
