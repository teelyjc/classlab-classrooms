package sessions

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/teelyjc/classlab/internal/config"
)

type SessionService struct {
	cfg               *config.SessionConfig
	sessionRepository *SessionRepository
}

func NewService(
	cfg *config.SessionConfig,
	sessionRepository *SessionRepository,
) *SessionService {
	return &SessionService{
		cfg:               cfg,
		sessionRepository: sessionRepository,
	}
}

func (u *SessionService) Create(userId string) (string, error) {
	currentTimestamp := time.Now()
	expiresTime, err := time.ParseDuration(u.cfg.SessionExpiresTime)
	if err != nil {
		return "", fmt.Errorf("cannot parse duration, %w", err)
	}

	expiresTimestamp := currentTimestamp.Add(expiresTime)

	var session = Session{
		Id:        uuid.NewString(),
		UserId:    userId,
		CreatedAt: currentTimestamp,
		ExpiredAt: expiresTimestamp,
		IpAddress: "",
		UserAgent: "",
	}

	if err := u.sessionRepository.Create(&session); err != nil {
		return "", err
	}

	signed := u.Sign(session.Id)
	return signed, nil
}

func (u *SessionService) Get(header string) (*Session, error) {
	unSigned := u.UnSign(header)
	if unSigned == "" {
		return nil, fmt.Errorf("session invalid")
	}

	session, err := u.sessionRepository.Get(unSigned)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (u *SessionService) Sign(input string) string {
	hmac := hmac.New(sha256.New, []byte(u.cfg.Secret))
	hmac.Write([]byte(input))

	digest := base64.StdEncoding.EncodeToString(hmac.Sum(nil))
	return fmt.Sprintf("%s.%s", input, strings.TrimRight(digest, "="))
}

func (u *SessionService) UnSign(input string) string {
	parts := strings.Split(input, ".")
	signed := u.Sign(parts[0])

	if sha1.Sum([]byte(signed)) == sha1.Sum([]byte(input)) {
		return parts[0]
	}
	return ""
}
