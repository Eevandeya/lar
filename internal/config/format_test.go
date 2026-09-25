package config

import "testing"

func TestFormatConfigError(t *testing.T) {
	err := ConfigError{
		Errors: []error{
			NestedFieldError{
				Field: "field1",
				Type:  Incomplete,
				Errors: []error{
					FieldError{Field: "field1.1"},
					FieldError{Field: "field1.2"},
				},
			},
			FieldError{Field: "field2", Type: Invalid},
			NestedFieldError{
				Field: "field3",
				Type:  Container,
				Errors: []error{
					FieldError{Field: "field3.1"},
					NestedFieldError{
						Field: "field3.2",
						Type:  Incomplete,
						Errors: []error{
							FieldError{Field: "field3.2.1", Type: Invalid},
							FieldError{Field: "field3.2.2"},
						},
					},
				},
			},
		},
	}

	str := FormatConfigError(err)

	t.Log(str)
}
