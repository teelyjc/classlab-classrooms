package repositories

import (
	"fmt"

	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/platforms"
)

type UserRepository struct {
	db *platforms.PostgreSQLx
}

func NewUserRepository(db *platforms.PostgreSQLx) domains.UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) List(options *domains.ListOptions) (*[]domains.User, error) {
	var users []domains.User
	query := `SELECT u.* FROM public.users u LIMIT $1 OFFSET $2`
	if err := r.db.DB.Select(&users, query, options.Limit, options.Offset); err != nil {
		return &[]domains.User{}, fmt.Errorf("cannot query to list users, %w", err)
	}

	return &users, nil
}

func (r *UserRepository) Get(id string) (*domains.User, error) {
	var user domains.User
	query := `SELECT u.* FROM public.users u WHERE u.id = $1`
	if err := r.db.DB.Get(&user, query, id); err != nil {
		return nil, fmt.Errorf("cannot query to get user, %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetByEmail(email string) (*domains.User, error) {
	var user domains.User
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

	if err := r.db.DB.Get(&i, query); err != nil {
		return false, fmt.Errorf("cannot query to count user with this email, %w", err)
	}

	if i > 0 {
		isAlreadyInUsed = true
	}

	return isAlreadyInUsed, nil
}

func (r *UserRepository) Create(user *domains.User) error {
	query := `INSERT INTO public.users (id, email, username, password, firstname, lastname, created_at, updated_at)
  	VALUES (:id, :email, :username, :password, :firstname, :lastname, :created_at, :updated_at)`
	if _, err := r.db.DB.Exec(query, user); err != nil {
		return fmt.Errorf("cannot execute to create user, %w", err)
	}

	return nil
}

func (r *UserRepository) GetBySessionId(id string) (*domains.User, error) {
	var user domains.User

	query := `SELECT u.* FROM public.users u
	INNER JOIN public.sessions s
	ON u.id = s.user_id
	WHERE s.id = $1`

	if err := r.db.DB.Get(&user, query, id); err != nil {
		return nil, fmt.Errorf("cannot query to get user from session id, %w", err)
	}
	return &user, nil
}
