package guardian

import "errors"

type GuardianError error

var (
	ErrUserAlreadyExists  GuardianError = errors.New("user already exists")
	ErrInvalidCredentials GuardianError = errors.New("invalid credentials")
)
