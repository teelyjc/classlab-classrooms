package sessions

import (
	"fmt"

	"github.com/teelyjc/classlab/internal/database"
)

type SessionRepository struct {
	db *database.SQL
}

func NewRepository(db *database.SQL) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func (r *SessionRepository) Create(session *Session) error {
	query := `INSERT INTO public.sessions (id, user_id, ip_address, user_agent, created_at, expired_at)
  	VALUES (:id, :user_id, :ip_address, :user_agent, :created_at, :expired_at)`

	if _, err := r.db.DB.NamedExec(query, session); err != nil {
		return fmt.Errorf("cannot create session, %w", err)
	}

	return nil
}

func (r *SessionRepository) Delete(session *Session) error {
	query := `DELETE FROM public.sessions WHERE id = :id`
	if _, err := r.db.DB.NamedExec(query, session); err != nil {
		return fmt.Errorf("cannot delete session, %w", err)
	}

	return nil
}

func (r *SessionRepository) Get(id string) (*Session, error) {
	var session Session

	query := `SELECT s.* FROM public.sessions s WHERE id = $1`
	if err := r.db.DB.Get(&session, query, id); err != nil {
		return nil, fmt.Errorf("cannot get session with id = %s, %w", id, err)
	}

	return &session, nil
}

func (r *SessionRepository) ListByUserId(id string) (*[]Session, error) {
	var sessions []Session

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
