package main

import (
	"github.com/struckchure/guardian"
)

func toPtr[T any](value T) *T {
	return &value
}

var database = NewDatabase()

var guardianConfig = &guardian.GuardianConfig[User]{
	CreateUser:      database.Add,
	GetUserByEmail:  database.Get,
	CheckUserExists: database.CheckUserExists,

	SetPassword: func(u *User, password string) User {
		u.Password = password
		return *u
	},
	ExtractId: func(u *User) guardian.UserId {
		return u.Id
	},
	ExtractPassword: func(u *User) string {
		return u.Password
	},

	HashPassword: func(s string) (*string, error) {
		return &s, nil
	},
	VerifyPassword: func(hashed string, password string) bool {
		return hashed == password
	},

	JWT_ACCESS_SECRET:  toPtr("access-secret"),
	JWT_ACCESS_EXPIRY:  toPtr(float32(86400)),
	JWT_REFRESH_SECRET: toPtr("refresh-secret"),
	JWT_REFRESH_EXPIRY: toPtr(float32(86400 * 7)),
	JWT_AUDIENCE:       toPtr("web-client"),
	JWT_ISSUER:         toPtr("server"),
}
