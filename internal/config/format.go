package config

import (
	"strings"
)

const baseIntent = "  "

func FormatConfigError(err *ConfigError) string {
	if err == nil {
		return ""
	}

	if err.IsEmpty() {
		return "invalid config"
	}

	builder := strings.Builder{}
	builder.WriteString("invalid config:\n")

	for idx := range len(err.Errors) {
		stack := []struct {
			Node   *FieldError
			Indent int
		}{{&err.Errors[idx], 1}}

		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			builder.WriteString(strings.Repeat(baseIntent, cur.Indent))
			builder.WriteString(cur.Node.Field)
			builder.WriteString(":")
			if cur.Node.Err != ErrInvalidSection && cur.Node.Err != nil {
				builder.WriteString(" ")
				builder.WriteString(cur.Node.Err.Error())
			}
			builder.WriteString("\n")

			for i := len(cur.Node.Errors) - 1; i >= 0; i-- {
				stack = append(stack, struct {
					Node   *FieldError
					Indent int
				}{&cur.Node.Errors[i], cur.Indent + 1})
			}
		}
	}

	return builder.String()
}
