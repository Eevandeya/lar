package config

import "testing"

func TestFormatConfigError(t *testing.T) {
	err := ConfigError{
		Errors: []error{
			NestedFieldError{
				Field: "field1",
				Type:  Incomplete,
				Errors: []error{
					FieldError{"field1.1"},
					FieldError{"field1.2"},
				},
			},
			FieldError{"field2"},
			NestedFieldError{
				Field: "field3",
				Type:  Container,
				Errors: []error{
					FieldError{"field3.1"},
					NestedFieldError{
						Field: "field3.2",
						Type:  Incomplete,
						Errors: []error{
							FieldError{"field3.2.1"},
							FieldError{"field3.2.2"},
						},
					},
				},
			},
		},
	}

	str := FormatConfigError(err)

	t.Log(str)
}
