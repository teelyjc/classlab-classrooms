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

func (r *ClassroomRepository) RemoveParticipantByUserId(userId string, classroomId int) error {
	query := `DELETE FROM public.participants WHERE classroom_id = $1 AND user_id = $2`
	if _, err := r.db.DB.Exec(query, classroomId, userId); err != nil {
		return fmt.Errorf("unable to remove participant from classroom, %w", err)
	}
	return nil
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

func (r *ClassroomRepository) GetInvitationByClassroonId(classroomId int) (*Invitation, error) {
	query := `SELECT i.* FROM public.invitations i WHERE i.classroom_id = $1 AND i.expired_at > $2 LIMIT 1`
	var invitation Invitation
	if err := r.db.DB.Get(&invitation, query, classroomId, time.Now()); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("unable to retrieve invitation with classroom id = %d, %w", classroomId, err)
	}
	return &invitation, nil
}

func (r *ClassroomRepository) UpsertInvitationCode(classroomId int, expiresTime time.Time, code string) error {
	query := `SELECT i.* FROM public.invitations i WHERE classroom_id = $1 LIMIT 1`
	var invitation Invitation

	if err := r.db.DB.Get(&invitation, query, classroomId); err != nil {
		if err == sql.ErrNoRows {
			query = `INSERT INTO public.invitations (classroom_id, code, created_at, expired_at)
				VALUES ($1, $2, $3, $4)`
			if _, err := r.db.DB.Exec(query, classroomId, code, time.Now(), expiresTime); err != nil {
				return fmt.Errorf("unable to create invitation, %w", err)
			}
		} else {
			return fmt.Errorf("unable to upsert invitation, %w", err)
		}
	} else {
		query = `UPDATE public.invitations
       SET
         code = $1,
         expired_at = $2
     WHERE classroom_id = $3`
		if _, err := r.db.DB.Exec(query, code, expiresTime, classroomId); err != nil {
			return fmt.Errorf("unable to update invitation, %w", err)
		}
		return nil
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

func (r *ClassroomRepository) JoinByInvitationCode(userId string, code string) error {
	return r.db.ExecuteTx(func(tx *sqlx.Tx) error {
		query := `SELECT
		      COUNT(u.*)
		  FROM public.users u
		  INNER JOIN public.participants p
		  ON p.user_id = u.id
		  INNER JOIN public.invitations i
		      ON i.classroom_id = p.classroom_id
		  WHERE p.user_id = $1 AND i.code = $2`

		i := 0

		if err := tx.Get(&i, query, userId, code); err != nil {
			return fmt.Errorf("unable to apply this code for this user: user = %s, code = %s, %w", userId, code, err)
		}

		if i > 0 {
			return fmt.Errorf("unable to apply this code for add this user to classroom, already joined")
		}

		query = `SELECT c.* FROM public.classrooms c
		INNER JOIN public.invitations i
		  ON c.id = i.classroom_id
		  WHERE i.code = $1`
		var classroom Classroom
		if err := tx.Get(&classroom, query, code); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("unable to retrieve classroom, not found")
			}
			return fmt.Errorf("unable to retrieve classroom from this code, %w", err)
		}

		query = `INSERT INTO public.participants (user_id, classroom_id, joined_at, role)
		VALUES ($1, $2, $3, $4)`
		if _, err := tx.Exec(query, userId, classroom.Id, time.Now(), ClassroomMember); err != nil {
			return fmt.Errorf("unable to apply this code to add this user: user = %s, code = %s, %w", userId, code, err)
		}
		return nil
	})
}

func (r *ClassroomRepository) ListParticipants(classroomId string) (*[]Participant, error) {
	users := []Participant{}
	query := `SELECT u.id, u.firstname, u.lastname, p.joined_at, p.role
  FROM public.users u
  INNER JOIN public.participants p ON u.id = p.user_id
  WHERE p.classroom_id = $1`
	if err := r.db.DB.Select(&users, query, classroomId); err != nil {
		return &users, fmt.Errorf("unable to listing participants for classroom id = %s, %w", classroomId, err)
	}
	return &users, nil
}

func (r *ClassroomRepository) UpdateClassroom(classroom *Classroom) error {
	query := `UPDATE public.classrooms
  SET
    title = :title,
    description = :description,
    updated_at = now()
  WHERE id = :id`
	if _, err := r.db.DB.NamedExec(query, classroom); err != nil {
		return fmt.Errorf("unable to execute for updating classroom, %w", err)
	}
	return nil
}
