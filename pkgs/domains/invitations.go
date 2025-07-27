package domains

import "time"

type Invitation struct {
	Id          int       `json:"id" db:"id"`
	ClassroomId int       `json:"classroomId" db:"classroom_id"`
	Code        string    `json:"code" db:"code"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	ExpiredAt   time.Time `json:"expiredAt" db:"expired_at"`
}
