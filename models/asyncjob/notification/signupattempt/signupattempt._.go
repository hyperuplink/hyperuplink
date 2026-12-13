package signupattempt

import (
	"fmt"

	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/common"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type SignupAttempt struct {
	Recipient *common.Recipient
	Subject   string
	Signin    *Signin
	System    *common.System
}

type Signin struct {
	Path string
	URL  string
}

func New(
	owner *user.User,
	subject string,
	signinPath string,
) (entity *SignupAttempt, err error) {
	entity = new(SignupAttempt)
	entity.Recipient = new(common.Recipient)
	entity.Signin = &Signin{Path: signinPath}
	entity.System = new(common.System)

	entity.Recipient.SetRecipient(owner)
	entity.Subject = subject

	return entity, nil
}

func (entity *SignupAttempt) SetSystem(sys *setting.System) {
	entity.System.SetSystem(sys)
	entity.Signin.URL = fmt.Sprintf("%s/%s", entity.System.BaseURL, entity.Signin.Path)
}

func (entity *SignupAttempt) GetRecipient() *common.Recipient {
	return entity.Recipient
}

func (entity *SignupAttempt) GetSubject() string {
	return entity.Subject
}
