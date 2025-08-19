package users

import "time"

type UserRole string

var (
	NormalUser UserRole = "Normal"
	ProUser    UserRole = "Pro"
)

var DefaultUserProfileImage string = "/users/default.png"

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
	Role              UserRole  `json:"role"              db:"role"`
}

type ListOptions struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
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
