package birthday

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Message returns the banner text for the celebrants, or "" if there are none.
func Message(celebrants []Celebrant) string {
	switch len(celebrants) {
	case 0:
		return ""
	case 1:
		c := celebrants[0]
		return fmt.Sprintf("Happy %s Birthday, %s! (%s)", ordinal(c.Age), isolate(c.Name), c.calendars())
	}

	parts := make([]string, len(celebrants))
	for i, c := range celebrants {
		// The no-break spaces keep the age on the same line as the name.
		parts[i] = fmt.Sprintf("%s\u00a0(%d,\u00a0%s)", isolate(c.Name), c.Age, c.calendars())
	}

	last := len(parts) - 1

	return fmt.Sprintf("Happy Birthday, %s and %s!", strings.Join(parts[:last], ", "), parts[last])
}

// isolate stops a name in Hebrew or Arabic letters from reordering the age and
// punctuation after it. It adds invisible characters, so other names are left alone.
func isolate(name string) string {
	if strings.ContainsFunc(name, func(r rune) bool { return unicode.In(r, unicode.Hebrew, unicode.Arabic) }) {
		return "\u2068" + name + "\u2069"
	}
	return name
}

// calendars names the calendar(s) the birthday falls in.
func (c Celebrant) calendars() string {
	switch {
	case c.English && c.Hebrew:
		return "English & Hebrew"
	case c.Hebrew:
		return "Hebrew"
	default:
		return "English"
	}
}

// ordinal returns n with its English suffix, such as 1st, 12th or 23rd.
func ordinal(n int) string {
	suffix := "th"

	if tens := n % 100; tens < 11 || tens > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}

	return strconv.Itoa(n) + suffix
}
