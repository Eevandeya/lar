package config

import (
	"errors"
	"strings"
)

const intent = "  "

func formatNestedFieldError(err error, level int, builder *strings.Builder) {
	var node NestedFieldError
	var leaf FieldError

	switch {
	case errors.As(err, &leaf):
		builder.WriteString(strings.Repeat(intent, level))
		builder.WriteString(leaf.Field)

		switch leaf.Type {
		case Missing:
			builder.WriteString(": required field is missing\n")
		case Invalid:
			builder.WriteString(": invalid field value\n")
		default:
			panic("invalid FieldError type")
		}

	case errors.As(err, &node):
		builder.WriteString(strings.Repeat(intent, level))
		builder.WriteString(node.Field)
		builder.WriteString(":")

		if node.Type == Incomplete {
			builder.WriteString(" incomplete config")
		}
		builder.WriteString("\n")

		for _, e := range node.Errors {
			formatNestedFieldError(e, level+1, builder)
		}
	}
}

func FormatConfigError(err ConfigError) string {
	if err.IsEmpty() {
		return "invalid config"
	}

	builder := strings.Builder{}
	builder.WriteString("Invalid config:\n")

	for _, e := range err.Errors {
		formatNestedFieldError(e, 1, &builder)
	}

	return builder.String()
}
