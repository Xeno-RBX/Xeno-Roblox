package lint

import "strings"

type Report struct {
	Lines       int  `json:"lines"`
	ParensDelta int  `json:"parens_delta"`
	BracesDelta int  `json:"braces_delta"`
	StrictMode  bool `json:"strict_mode"`
}

func CheckSource(src string) Report {
	lines := strings.Split(src, "\n")
	return Report{
		Lines:       len(lines),
		ParensDelta: strings.Count(src, "(") - strings.Count(src, ")"),
		BracesDelta: strings.Count(src, "{") - strings.Count(src, "}"),
		StrictMode:  strings.Contains(src, "--!strict"),
	}
}
