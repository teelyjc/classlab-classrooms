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

func (r *sessionRepository) Create(session *domains.Session) (err error) {
	query := `INSERT INTO public.sessions (id, user_id, ip_address, user_agent, created_at, expired_at)
  VALUES (:id, :user_id, :user_agent, :created_at, :expired_at)`

	if _, err = r.db.DB.NamedExec(query, session); err != nil {
		err = fmt.Errorf("cannot create session, %w", err)
	}

	return
}

func (r *sessionRepository) Delete(session *domains.Session) (err error) {
	query := `DELETE FROM public.sessions WHERE id = :id`
	if _, err = r.db.DB.NamedExec(query, session); err != nil {
		err = fmt.Errorf("cannot delete session, %w", err)
	}

	return
}

func (r *sessionRepository) Get(id string) (session *domains.Session, err error) {
	query := `SELECT s.* FROM public.sessions s WHERE id = $1`
	if err = r.db.DB.Get(query, id); err != nil {
		err = fmt.Errorf("cannot get session with id = %s, %w", id, err)
	}

	return
}
