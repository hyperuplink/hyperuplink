package setting

import "encoding/json"

type AddressType int

const (
	EmailOnly   AddressType = 0
	JID         AddressType = 1
	EmailAndJID AddressType = 2
)

type Auth struct {
	AddressType AddressType `json:"allowed_address_type"` // 0: EmailOnly, 1: JID, 2: Email and JID

	NewAccountDays         int  `json:"new_account_days"`
	NewAccountPostsPerHour int  `json:"new_account_posts_per_hour"`
	NewAccountLinks        bool `json:"new_account_links"`
	FirstPostApproval      bool `json:"first_post_approval"`
}

func NewAuth() Auth {
	return Auth{
		AddressType:            EmailOnly,
		NewAccountDays:         7,
		NewAccountPostsPerHour: 5,
	}
}

func (a *Auth) UnmarshalJSON(data []byte) error {
	type auth Auth

	stored := auth(NewAuth())
	if err := json.Unmarshal(data, &stored); err != nil {
		return err
	}

	*a = Auth(stored)
	return nil
}
