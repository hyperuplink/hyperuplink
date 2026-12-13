package report

import "testing"

func TestSanitizeReturnKeepsOnlyTopicAddresses(t *testing.T) {
	for in, want := range map[string]string{
		"_general/lobby/welcome-to-the-board#post-3hKqZ8": "_general/lobby/welcome-to-the-board#post-3hKqZ8",
		"_general/lobby/welcome":                          "_general/lobby/welcome",
		"_general/lobby/#post-3hKqZ8":                     "_general/lobby/#post-3hKqZ8",
		"//evil.example/x":                                "",
		"/\\evil.example":                                 "",
		"https://evil.example/":                           "",
		"_general/lobby/welcome?x=1":                      "",
		"_general/lobby/welcome#post-x\"><b>":             "",
		"session/signout":                                 "",
		"":                                                "",
	} {
		if got := sanitizeReturn(in); got != want {
			t.Errorf("sanitizeReturn(%q) = %q, want %q", in, got, want)
		}
	}
}
