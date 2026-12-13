Hello {{.Recipient.Username}},

Welcome to {{.System.Name}}! Open the following link and press Confirm to activate your account:

{{.Signup.URL}}

The link works once and expires after 24 hours. If it doesn't open, enter this token on the confirmation page instead:

`{{.Signup.Token}}`
