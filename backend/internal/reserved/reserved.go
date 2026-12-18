package reserved

import (
	"regexp"
	"strings"
)

var slugPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{4,32}$`)

var reservedSlugs = map[string]struct{}{
	"login":        {},
	"register":     {},
	"signup":       {},
	"logout":       {},
	"admin":        {},
	"api":          {},
	"dashboard":    {},
	"settings":     {},
	"static":       {},
	"assets":       {},
	"health":       {},
	"healthz":      {},
	"docs":         {},
	"me":           {},
	"auth":         {},
	"favicon.ico":  {},
	"robots.txt":   {},
}

const AdminEmail = "rodericliu@gmail.com"

func IsReservedEmail(normalized string) bool {
	return normalized == AdminEmail
}

func ValidSlugFormat(slug string) bool {
	return slugPattern.MatchString(slug)
}

func IsReservedSlug(slug string) bool {
	_, ok := reservedSlugs[strings.ToLower(slug)]
	return ok
}