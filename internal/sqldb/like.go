package sqldb

import "strings"

// likeContains builds a LIKE pattern that matches s as a literal substring.
// %, _, and the escape character itself are escaped.
// The escape character is '!' so the SQL clause stays valid on MySQL, where
// a backslash in ESCAPE '\' would terminate the string literal.
func likeContains(s string) string {
	return "%" + escapeLike(s) + "%"
}

func escapeLike(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '!', '%', '_':
			b.WriteByte('!')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

const likeEscapeSQL = ` ESCAPE '!'`
