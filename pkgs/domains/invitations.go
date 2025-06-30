package domains

type Invitation struct {
	Id string `json:"id" db:"id"`
}

type InvitationRepository interface{}

type InvitationUsecases interface{}
