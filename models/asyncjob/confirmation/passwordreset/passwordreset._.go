package passwordreset

import (
	"fmt"

	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/common"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type PasswordReset struct {
	Recipient *common.Recipient
	Subject   string
	Reset     *Reset
	System    *common.System
}

type Reset struct {
	Token string
	Path  string
	URL   string
}

func New(
	forUser *user.User,
	subject string,
	token string,
	resetPath string,
) (entity *PasswordReset, err error) {
	entity = new(PasswordReset)
	entity.Recipient = new(common.Recipient)
	entity.Reset = &Reset{Token: token, Path: resetPath}
	entity.System = new(common.System)

	entity.Recipient.SetRecipient(forUser)
	entity.Subject = subject

	return entity, nil
}

func (entity *PasswordReset) SetSystem(sys *setting.System) {
	entity.System.SetSystem(sys)
	entity.Reset.URL = fmt.Sprintf("%s/%s", entity.System.BaseURL, entity.Reset.Path)
}

func (entity *PasswordReset) GetRecipient() *common.Recipient {
	return entity.Recipient
}

func (entity *PasswordReset) GetSubject() string {
	return entity.Subject
}
