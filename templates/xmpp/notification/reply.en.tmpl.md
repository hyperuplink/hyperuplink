Hello {{.Recipient.Username}},

{{.Reply.ByUsername}} replied to "{{.Reply.Topic.Name}}" in {{.Reply.Category.Name}}/{{.Reply.Forum.Name}} with:

{{.Reply.Text}}

You can view the latest reply at {{.Reply.URL}}
{{- if .Unsubscribe }}

To stop these notifications, open: {{.Unsubscribe.URL}}
{{- end }}
