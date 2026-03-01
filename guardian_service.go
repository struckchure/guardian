package guardian

type IGuardianService[T any] interface {
	LoginWithPassword(LoginWithPasswordPayload) (*Tokens, error)
	RegisterWithPassword(T) (*Tokens, error)
	AuthenticateWithSocial(AuthenticateWithSocialPayload) (*Tokens, error)
}

type Guardian[T any] struct {
	config       *GuardianConfig[T]
	tokenService IGuardianTokenService
}

func NewGuardian[T any](config *GuardianConfig[T]) IGuardianService[T] {
	tokenService := NewGuardianTokenService(&GuardianTokenService{
		JWT_ACCESS_SECRET:  config.JWT_ACCESS_SECRET,
		JWT_ACCESS_EXPIRY:  config.JWT_ACCESS_EXPIRY,
		JWT_REFRESH_SECRET: config.JWT_REFRESH_SECRET,
		JWT_REFRESH_EXPIRY: config.JWT_REFRESH_EXPIRY,
		JWT_AUDIENCE:       config.JWT_AUDIENCE,
		JWT_ISSUER:         config.JWT_ISSUER,
	})

	return &Guardian[T]{
		config:       config,
		tokenService: tokenService,
	}
}

func (g *Guardian[T]) LoginWithPassword(payload LoginWithPasswordPayload) (*Tokens, error) {
	user, err := g.config.GetUserByEmail(payload.Email)
	if err != nil {
		return nil, err
	}

	password := g.config.ExtractPassword(user)
	if !g.config.VerifyPassword(password, payload.Password) {
		return nil, ErrInvalidCredentials
	}

	userId := g.config.ExtractId(user).String()

	return g.tokenService.GenerateTokens(userId)
}

func (g *Guardian[T]) RegisterWithPassword(payload T) (*Tokens, error) {
	userExists, err := g.config.CheckUserExists(payload)
	if err != nil {
		return nil, err
	}
	if userExists {
		return nil, ErrUserAlreadyExists
	}

	password := g.config.ExtractPassword(&payload)
	hashedPassword, err := g.config.HashPassword(password)
	if err != nil {
		return nil, err
	}

	payload = g.config.SetPassword(&payload, *hashedPassword)

	user, err := g.config.CreateUser(payload)
	if err != nil {
		return nil, err
	}

	userId := g.config.ExtractId(user).String()

	return g.tokenService.GenerateTokens(userId)
}

func (g *Guardian[T]) AuthenticateWithSocial(payload AuthenticateWithSocialPayload) (*Tokens, error) {
	return nil, nil
}
