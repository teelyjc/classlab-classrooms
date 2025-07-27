package domains

import "time"

type Session struct {
	Id        string    `json:"id"        db:"id"`
	UserId    string    `json:"userId"    db:"user_id"`
	IpAddress string    `json:"ipAddress" db:"ip_address"`
	UserAgent string    `json:"userAgent" db:"user_agent"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	ExpiredAt time.Time `json:"expiredAt" db:"expired_at"`
}

type (
	SessionRepository interface {
	}
	SessionUsecases interface {
		Sign(input string) string
		UnSign(input string) string
	}
)
