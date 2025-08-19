package classrooms

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/teelyjc/classlab/internal/database"
)

type ClassroomRepository struct {
	db *database.SQL
}

func NewRepository(db *database.SQL) *ClassroomRepository {
	return &ClassroomRepository{
		db: db,
	}
}

func (r *ClassroomRepository) Create(userId string, classroom *Classroom) error {
	return r.db.ExecuteTx(func(tx *sqlx.Tx) error {
		_, err := tx.NamedExec(`
    INSERT INTO public.classrooms (id, title, description, created_at, updated_at)
    VALUES (:id, :title, :description, :created_at, :updated_at)
    `, classroom)
		if err != nil {
			return fmt.Errorf("unable to create classroom, %w", err)
		}

		_, err = tx.Exec(`
    INSERT INTO public.participants (user_id, classroom_id, joined_at, role)
    VALUES ($1, $2, $3, $4)
    `, userId, classroom.Id, time.Now(), ClassroomOwner)
		if err != nil {
			return fmt.Errorf("unable to add participant as owner, %w", err)
		}

		return nil
	})
}

func (r *ClassroomRepository) List(userId string, options *ListOptions) (*[]ShortInfoClassroom, error) {
	classrooms := []ShortInfoClassroom{}
	query := `
  SELECT
    c.*,
    (
      SELECT
        COUNT(icp.*)
      FROM public.participants icp
      WHERE icp.classroom_id = c.id
    ) as participant_count,
    (
      SELECT
        COUNT(a.*)
      FROM public.assignments a
      WHERE a.classroom_id = c.id
    ) as assignment_count,
    (
      SELECT
        CONCAT(u.firstname, ' ', u.lastname)
      FROM public.users u
      INNER JOIN public.participants cp3
        ON u.id = cp3.user_id
      LIMIT 1
    ) as owner_name
  FROM public.classrooms c
  INNER JOIN public.participants cp
      ON c.id = cp.classroom_id
  WHERE cp.user_id = $1
  GROUP BY c.id
  LIMIT $2 OFFSET $3
  `
	if err := r.db.DB.Select(&classrooms, query, userId, options.Limit, options.Offset); err != nil {
		return nil, fmt.Errorf("unable to list all classroom for user id = %s, %w", userId, err)
	}

	return &classrooms, nil
}

func (r *ClassroomRepository) Get(id int) (*ShortInfoClassroom, error) {
	var classroom ShortInfoClassroom
	query := `
  SELECT
    c.*,
    (
      SELECT
        COUNT(cp.*)
      FROM public.participants cp
      WHERE cp.classroom_id = c.id
    ) as participant_count,
    (
      SELECT
        COUNT(ca.*)
      FROM public.assignments ca
      WHERE ca.classroom_id = c.id
    ) as assignment_count,
    (
      SELECT
        CONCAT(u.firstname, ' ', u.lastname)
      FROM public.users u
      INNER JOIN public.participants cp3
        ON u.id = cp3.user_id
      LIMIT 1
    ) as owner_name
  FROM public.classrooms c
  WHERE id = $1
  GROUP BY c.id
  `
	if err := r.db.DB.Get(&classroom, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("unable to get a classroom which id is %d, %w", id, err)
	}
	return &classroom, nil
}

func (r *ClassroomRepository) CreateInvitation(invitation *Invitation) error {
	query := `INSERT INTO public.invitations (classroom_id, code, created_at, expired_at)
  VALUES (:classroom_id, :code, :created_at, :expired_at)`
	if _, err := r.db.DB.NamedExec(query, invitation); err != nil {
		return fmt.Errorf("unable to create an invitation, %w", err)
	}
	return nil
}

func (r *ClassroomRepository) DeleteInvitation(invitationId int) error {
	query := `DELETE FROM public.invitations WHERE id = $1`
	if _, err := r.db.DB.Exec(query, invitationId); err != nil {
		return fmt.Errorf("unable to delete an invitation, %w", err)
	}
	return nil
}

func (r *ClassroomRepository) AddParticipant(userId string, classroomId int) error {
	return r.db.ExecuteTx(func(tx *sqlx.Tx) error {
		query := `SELECT COUNT(u.*) FROM public.users u WHERE u.id = $1`
		i := 0
		if err := tx.Get(&i, query); err != nil {
			return fmt.Errorf("unable to get user, %w", err)
		}
		if i > 0 {
			return fmt.Errorf("user is already joined")
		}

		query = `
    INSERT INTO public.participants (user_id, classroom_id, joined_at)
    VALUES ($1, $2, $3)`
		if _, err := tx.Exec(query, userId, classroomId, time.Now()); err != nil {
			return fmt.Errorf("unable to add user into classroom, %w", err)
		}

		return nil
	})
}
