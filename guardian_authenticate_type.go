package guardian

type LoginWithPasswordPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthenticateWithSocialPayload struct {
	Provider GuardianProvider `json:"provider"`
	Code     *string          `json:"code"`
}
