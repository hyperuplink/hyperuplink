Hello {{.Recipient.Username}},

Someone asked to reset the password of your account at {{.System.Name}}. Open the following link to choose a new password:

{{.Reset.URL}}

The link works once and expires after one hour. If it doesn't open, enter this token on the reset page instead:

`{{.Reset.Token}}`

If you didn't ask for this, ignore this message, and your password stays as it is.
