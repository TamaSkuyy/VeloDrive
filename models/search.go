package models

import "strings"

// likeEscaper escapes the wildcard characters of a SQL LIKE pattern, so user
// input matches literally. PostgreSQL treats a backslash as the escape
// character.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// LikeContains returns a case-insensitive contains pattern for term.
func LikeContains(term string) string {
	return "%" + likeEscaper.Replace(term) + "%"
}
