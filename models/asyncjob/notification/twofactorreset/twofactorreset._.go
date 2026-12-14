package twofactorreset

import (
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/common"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type TwofactorReset struct {
	Recipient *common.Recipient
	Subject   string
	System    *common.System
}

func New(
	forUser *user.User,
	subject string,
) (entity *TwofactorReset, err error) {
	entity = new(TwofactorReset)
	entity.Recipient = new(common.Recipient)
	entity.System = new(common.System)

	entity.Recipient.SetRecipient(forUser)
	entity.Subject = subject

	return entity, nil
}

func (entity *TwofactorReset) SetSystem(sys *setting.System) {
	entity.System.SetSystem(sys)
}

func (entity *TwofactorReset) GetRecipient() *common.Recipient {
	return entity.Recipient
}

func (entity *TwofactorReset) GetSubject() string {
	return entity.Subject
}
