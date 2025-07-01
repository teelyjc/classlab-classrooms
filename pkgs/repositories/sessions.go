package repositories

import (
	"fmt"

	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/platforms"
)

type sessionRepository struct {
	db *platforms.PostgreSQLx
}

func NewSessionRepository(db *platforms.PostgreSQLx) domains.SessionRepository {
	return &sessionRepository{
		db: db,
	}
}

func (r *sessionRepository) Create(session *domains.Session) error {
	query := `INSERT INTO public.sessions (id, user_id, ip_address, user_agent, created_at, expired_at)
  	VALUES (:id, :user_id, :user_agent, :created_at, :expired_at)`

	if _, err := r.db.DB.NamedExec(query, session); err != nil {
		return fmt.Errorf("cannot create session, %w", err)
	}

	return nil
}

func (r *sessionRepository) Delete(session *domains.Session) error {
	query := `DELETE FROM public.sessions WHERE id = :id`
	if _, err := r.db.DB.NamedExec(query, session); err != nil {
		return fmt.Errorf("cannot delete session, %w", err)
	}

	return nil
}

func (r *sessionRepository) Get(id string) (*domains.Session, error) {
	var session domains.Session
	query := `SELECT s.* FROM public.sessions s WHERE id = $1`
	if err := r.db.DB.Get(session, query, id); err != nil {
		return nil, fmt.Errorf("cannot get session with id = %s, %w", id, err)
	}

	return &session, nil
}

func (r *sessionRepository) ListByUserId(id string) (*[]domains.Session, error) {
	var sessions []domains.Session
	query := `SELECT
	s.*
	FROM public.sessions s
	INNER JOIN public.users u
	ON s.user_id = u.id
	WHERE u.id = $1`

	if err := r.db.DB.Get(&sessions, query, id); err != nil {
		return nil, fmt.Errorf("cannot query to list all sessions, %w", err)
	}

	return &sessions, nil
}
