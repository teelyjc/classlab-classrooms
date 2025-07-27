package domains

type AuthUsecases interface {
	SignIn(*SignInUser) error
	SignOut(header string) error
	Me(header string) (*User, error)
}

type (
	SignInUser struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
)
