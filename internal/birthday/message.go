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
	return calendarNames(c.English, c.Hebrew)
}

// calendars names the calendar(s) the anniversary falls in.
func (a Anniversary) calendars() string {
	return calendarNames(a.English, a.Hebrew)
}

func calendarNames(english, hebrew bool) string {
	switch {
	case english && hebrew:
		return "English & Hebrew"
	case hebrew:
		return "Hebrew"
	default:
		return "English"
	}
}

// Lines returns the banner's lines: the birthdays, then the anniversaries in
// the standard wording, then each anniversary with its own wording.
func Lines(celebrants []Celebrant, anniversaries []Anniversary) []string {
	var lines []string

	if line := Message(celebrants); line != "" {
		lines = append(lines, line)
	}

	var standard []Anniversary
	var custom []string

	for _, a := range anniversaries {
		if a.Message == "" {
			standard = append(standard, a)
			continue
		}

		custom = append(custom, strings.NewReplacer(
			"{years}", strconv.Itoa(a.Years),
			"{nth}", ordinal(a.Years),
			"{calendar}", a.calendars(),
		).Replace(a.Message))
	}

	if line := anniversaryMessage(standard); line != "" {
		lines = append(lines, line)
	}

	return append(lines, custom...)
}

// anniversaryMessage returns the standard text for the anniversaries, or "" if
// there are none.
func anniversaryMessage(anniversaries []Anniversary) string {
	switch len(anniversaries) {
	case 0:
		return ""
	case 1:
		a := anniversaries[0]
		return fmt.Sprintf("Happy %s Anniversary, %s! (%s)", ordinal(a.Years), isolate(a.Names), a.calendars())
	}

	parts := make([]string, len(anniversaries))
	for i, a := range anniversaries {
		parts[i] = fmt.Sprintf("%s\u00a0(%d,\u00a0%s)", isolate(a.Names), a.Years, a.calendars())
	}

	last := len(parts) - 1

	return fmt.Sprintf("Happy Anniversary, %s and %s!", strings.Join(parts[:last], ", "), parts[last])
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
