package emailchanged

import (
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/common"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type EmailChanged struct {
	Recipient *common.Recipient
	Subject   string
	Changed   *Changed
	System    *common.System
}

type Changed struct {
	Address string
}

func New(
	forUser *user.User,
	oldAddress string,
	oldIsJID bool,
	subject string,
) (entity *EmailChanged, err error) {
	entity = new(EmailChanged)
	entity.Recipient = new(common.Recipient)
	entity.Changed = &Changed{Address: forUser.Email}
	entity.System = new(common.System)

	entity.Recipient.SetRecipient(forUser)
	entity.Recipient.Address = oldAddress
	entity.Recipient.IsJID = oldIsJID
	entity.Subject = subject

	return entity, nil
}

func (entity *EmailChanged) SetSystem(sys *setting.System) {
	entity.System.SetSystem(sys)
}

func (entity *EmailChanged) GetRecipient() *common.Recipient {
	return entity.Recipient
}

func (entity *EmailChanged) GetSubject() string {
	return entity.Subject
}
