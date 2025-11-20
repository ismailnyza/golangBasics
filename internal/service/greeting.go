package service

import (
	"fmt"
	"strings"
)

// GreetingService is the interface for the greeting service.
type GreetingService interface {
	Greet(name string) (string, error)
}

// NewGreetingService creates a new greeting service.
func NewGreetingService() GreetingService {
	return &greetingService{}
}

type greetingService struct{}

// Greet returns a greeting for the given name.
func (s *greetingService) Greet(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("invalid input")
	}
	firstLetter := strings.ToLower(string(name[0]))
	if firstLetter >= "a" && firstLetter <= "m" {
		return fmt.Sprintf("Hello %s", name), nil
	}
	return "", fmt.Errorf("invalid input")
}
