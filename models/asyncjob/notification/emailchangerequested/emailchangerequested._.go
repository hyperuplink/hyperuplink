package emailchangerequested

import (
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/common"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type EmailChangeRequested struct {
	Recipient *common.Recipient
	Subject   string
	Change    *Change
	System    *common.System
}

type Change struct {
	Address string
}

func New(
	forUser *user.User,
	newAddress string,
	subject string,
) (entity *EmailChangeRequested, err error) {
	entity = new(EmailChangeRequested)
	entity.Recipient = new(common.Recipient)
	entity.Change = &Change{Address: newAddress}
	entity.System = new(common.System)

	entity.Recipient.SetRecipient(forUser)
	entity.Subject = subject

	return entity, nil
}

func (entity *EmailChangeRequested) SetSystem(sys *setting.System) {
	entity.System.SetSystem(sys)
}

func (entity *EmailChangeRequested) GetRecipient() *common.Recipient {
	return entity.Recipient
}

func (entity *EmailChangeRequested) GetSubject() string {
	return entity.Subject
}
