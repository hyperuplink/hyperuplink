Hello {{.Recipient.Username}},

Someone asked to change the address of the account {{.Recipient.Username}} at {{.System.Name}} to this one. Open the following link and press Confirm to make the change:

{{.Change.URL}}

The link works once and expires after 24 hours. If it doesn't open, enter this token on the confirmation page instead:

`{{.Change.Token}}`

If you didn't ask for this, ignore this message, and the account keeps its address.
