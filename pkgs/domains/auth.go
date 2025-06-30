package domains

type AuthUsecases interface {
	SignIn() error
	SignOut() error
	Me()
}
