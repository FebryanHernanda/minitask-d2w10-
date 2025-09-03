package utils

import (
	"errors"
	"strings"
)

func ValidateProductName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("product name cannot be empty")
	}
	if len(name) < 3 {
		return errors.New("product name must be at least 3 characters")
	}
	return nil
}

func ValidateProductPrice(price int) error {
	if price <= 0 {
		return errors.New("product price must be greater than zero")
	}
	return nil
}
