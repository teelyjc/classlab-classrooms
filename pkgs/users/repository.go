package users

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/teelyjc/classlab/internal/database"
)

type UserRepository struct {
	db *database.SQL
}

func NewRepository(db *database.SQL) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) List(options *ListOptions) (*[]User, error) {
	var users []User
	query := `SELECT u.* FROM public.users u LIMIT $1 OFFSET $2`
	if err := r.db.DB.Select(&users, query, options.Limit, options.Offset); err != nil {
		return &[]User{}, fmt.Errorf("cannot query to list users, %w", err)
	}

	return &users, nil
}

func (r *UserRepository) Get(id string) (*User, error) {
	var user User
	query := `SELECT u.* FROM public.users u WHERE u.id = $1`
	if err := r.db.DB.Get(&user, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("unable to get user, %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetByEmail(email string) (*User, error) {
	var user User
	query := `SELECT u.* FROM public.users u WHERE u.email = $1`
	if err := r.db.DB.Get(&user, query); err != nil {
		return nil, fmt.Errorf("cannot query to get user by email, %w", err)
	}

	return &user, nil
}

func (r *UserRepository) IsEmailAlreadyInUsed(email string) (bool, error) {
	isAlreadyInUsed := false
	i := 0
	query := `SELECT COUNT(u.*) FROM public.users u WHERE u.email = $1`

	if err := r.db.DB.Get(&i, query, email); err != nil {
		return false, fmt.Errorf("cannot query to count user with this email, %w", err)
	}

	if i > 0 {
		isAlreadyInUsed = true
	}

	return isAlreadyInUsed, nil
}

func (r *UserRepository) Create(user *User) error {
	query := `INSERT INTO public.users (id, email, username, password, firstname, lastname, created_at, updated_at, role)
  	VALUES (:id, :email, :username, :password, :firstname, :lastname, :created_at, :updated_at, :role)`
	if _, err := r.db.DB.NamedExec(query, user); err != nil {
		return fmt.Errorf("cannot execute to create user, %w", err)
	}

	return nil
}

func (r *UserRepository) GetBySessionId(id string) (*User, error) {
	var user User

	query := `SELECT u.* FROM public.users u
	INNER JOIN public.sessions s
	ON u.id = s.user_id
	WHERE s.id = $1`

	if err := r.db.DB.Get(&user, query, id); err != nil {
		return nil, fmt.Errorf("cannot query to get user from session id, %w", err)
	}
	return &user, nil
}

func (r *UserRepository) GetByUsername(username string) (*User, error) {
	var user User
	query := `SELECT u.* FROM public.users u WHERE u.username = $1`
	if err := r.db.DB.Get(&user, query, username); err != nil {
		return nil, fmt.Errorf("cannot query to get user from username, %w", err)
	}
	return &user, nil
}
