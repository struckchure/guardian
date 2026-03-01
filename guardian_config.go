package guardian

type UserId interface {
	String() string
}

// T -> User
type GuardianConfig[T any] struct {
	CreateUser      func(T) (*T, error)
	GetUserByEmail  func(string) (*T, error)
	CheckUserExists func(T) (bool, error)
	SetPassword     func(*T, string) T
	ExtractId       func(*T) UserId
	ExtractPassword func(*T) string

	HashPassword   func(string) (*string, error)
	VerifyPassword func(hashed string, raw string) bool

	// jwt
	JWT_ACCESS_SECRET  *string
	JWT_REFRESH_SECRET *string
	JWT_ACCESS_EXPIRY  *float32 // in seconds
	JWT_REFRESH_EXPIRY *float32 // in seconds
	JWT_AUDIENCE       *string
	JWT_ISSUER         *string

	// oauth providers

	GOOGLE_CLIENT_ID     *string
	GOOGLE_CLIENT_SECRET *string
	GOOGLE_REDIRECT_URI  *string

	GITHUB_CLIENT_ID     *string
	GITHUB_CLIENT_SECRET *string
	GITHUB_REDIRECT_URI  *string
}
