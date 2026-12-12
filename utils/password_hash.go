package utils

func HashPassword(password string) []byte

func ComparePassword(password, hash []byte) bool
