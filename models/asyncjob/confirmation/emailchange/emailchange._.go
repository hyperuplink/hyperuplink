package emailchange

import (
	"fmt"

	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/common"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type EmailChange struct {
	Recipient *common.Recipient
	Subject   string
	Change    *Change
	System    *common.System
}

type Change struct {
	Token string
	Path  string
	URL   string
}

func New(
	forUser *user.User,
	subject string,
	token string,
	confirmPath string,
) (entity *EmailChange, err error) {
	entity = new(EmailChange)
	entity.Recipient = new(common.Recipient)
	entity.Change = &Change{Token: token, Path: confirmPath}
	entity.System = new(common.System)

	entity.Recipient.SetRecipient(forUser)
	entity.Recipient.Address = forUser.EmailUnconfirmed
	entity.Recipient.IsJID = forUser.EmailUnconfirmedIsJID
	entity.Subject = subject

	return entity, nil
}

func (entity *EmailChange) SetSystem(sys *setting.System) {
	entity.System.SetSystem(sys)
	entity.Change.URL = fmt.Sprintf("%s/%s", entity.System.BaseURL, entity.Change.Path)
}

func (entity *EmailChange) GetRecipient() *common.Recipient {
	return entity.Recipient
}

func (entity *EmailChange) GetSubject() string {
	return entity.Subject
}
