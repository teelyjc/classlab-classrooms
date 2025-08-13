package domains

import "time"

type User struct {
	Id                string    `json:"id"                db:"id"`
	Email             *string   `json:"email"             db:"email"`
	Username          string    `json:"username"          db:"username"`
	Password          *string   `json:"-"                 db:"password"`
	Firstname         string    `json:"firstname"         db:"firstname"`
	Lastname          string    `json:"lastname"          db:"lastname"`
	ProfilePictureUrl *string   `json:"profilePictureUrl" db:"profile_picture_url"`
	CreatedAt         time.Time `json:"createdAt"         db:"created_at"`
	UpdatedAt         time.Time `json:"updatedAt"         db:"updated_at"`
}

type (
	CreateUser struct {
		Email     string `json:"email"`
		Username  string `json:"username"`
		Password  string `json:"password"`
		Firstname string `json:"firstname"`
		Lastname  string `json:"lastname"`
	}
	UpdateUser struct {
		Password  string `json:"password"`
		Firstname string `json:"firstname"`
		Lastname  string `json:"lastname"`
	}
)

type (
	UserRepository interface {
		Get(id string) (*User, error)
		List(options *ListOptions) (*[]User, error)
		Create(user *User) error
		IsEmailAlreadyInUsed(email string) (bool, error)
		GetByUsername(username string) (*User, error)
		GetBySessionId(id string) (*User, error)
	}

	UserUsecases interface {
		SignUp(create *CreateUser) error
		GetUserByUsername(username string) (*User, error)
		GetBySessionId(id string) (*User, error)
	}
)
