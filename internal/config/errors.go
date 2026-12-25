package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Error struct {
	Err error
}

func (e *Error) Error() string {
	return e.Err.Error()
}

func (e *Error) Unwrap() error {
	return e.Err
}

type NoCapabilitiesErr struct {
	Machines []string
}

func (e NoCapabilitiesErr) Error() string {
	return "following machines have no capabilities: " + strings.Join(e.Machines, ", ")
}

type ParseError struct {
	Err error
}

func (e *ParseError) Error() string {
	return e.Err.Error()
}

func (e *ParseError) Unwrap() error {
	return e.Err
}

// ConfigError is the root of the config error tree.
// It used to collect all errors found during config validation.
type ConfigError struct {
	Errors []FieldError
}

func find(root *ConfigError, fieldPath []string) (bool, *FieldError) {
	if root == nil || len(fieldPath) < 1 {
		return false, nil
	}

	// Empty path segments are not allowed
	if slices.Contains(fieldPath, "") {
		return false, nil
	}
	pathIdx := 0

	var prev *FieldError
	var cur *FieldError

	found := false
	for i := range len(root.Errors) {
		if root.Errors[i].Field == fieldPath[pathIdx] {
			cur = &root.Errors[i]
			found = true
			break
		}
	}
	if !found {
		return false, nil
	}

outer:
	for {
		if pathIdx == len(fieldPath)-1 {
			return true, prev
		}

		prev = cur
		for idx := range len(cur.Errors) {
			if cur.Errors[idx].Field == fieldPath[pathIdx+1] {
				cur = &cur.Errors[idx]
				pathIdx++
				continue outer
			}
		}

		return false, prev
	}
}

func (e *ConfigError) Merge(other *ConfigError) {
	if other == nil || e == nil {
		return
	}

	for idx := range len(other.Errors) {
		stack := []struct {
			Node *FieldError
			Path []string
		}{{&other.Errors[idx], []string{other.Errors[idx].Field}}}

		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if ok, parent := find(e, cur.Path); !ok {
				if parent == nil {
					e.AddError(*cur.Node)
					fmt.Println(cur.Path)
				} else {
					parent.AddError(*cur.Node)
				}
			} else if len(cur.Node.Errors) != 0 {
				for i := len(cur.Node.Errors) - 1; i >= 0; i-- {
					child := &cur.Node.Errors[i]
					childPath := append(slices.Clone(cur.Path), child.Field)

					stack = append(stack, struct {
						Node *FieldError
						Path []string
					}{child, childPath})
				}
			}
		}
	}
}

func (e *ConfigError) AddIfNotEmpty(child FieldError) {
	if len(child.Errors) > 0 {
		e.Errors = append(e.Errors, child)
	}
}

func (e *ConfigError) Add(fieldName string, err error) {
	e.Errors = append(e.Errors, FieldError{Field: fieldName, Err: err})
}

func (e *ConfigError) AddError(child FieldError) {
	e.Errors = append(e.Errors, child)
}

func (e *ConfigError) IsEmpty() bool {
	return len(e.Errors) == 0
}

func (e ConfigError) Error() string {
	return "invalid config"
}

var (
	ErrMissing       = errors.New("missing required value")
	ErrInvalidValue  = errors.New("invalid value")
	ErrInvalidFormat = errors.New("invalid format")
	ErrEmptyValue    = errors.New("empty value")
	ErrTooShort      = errors.New("value is too short")

	ErrIncompleteSection = errors.New("section is incomplete")
	ErrInvalidSection    = errors.New("section is invalid")
)

// FieldError represents an error in a config section.
// It used to contain errors from individual fields or other nested sections.
type FieldError struct {
	Field  string
	Err    error
	Errors []FieldError
}

func (e FieldError) Error() string {
	return e.Field + ": " + e.Err.Error()
}

func (e *FieldError) AddIfNotEmpty(child FieldError) {
	if len(child.Errors) > 0 {
		e.Errors = append(e.Errors, child)
	}
}

func (e *FieldError) Add(fieldName string, err error) {
	e.Errors = append(e.Errors, FieldError{Field: fieldName, Err: err})
}

func (e *FieldError) AddError(child FieldError) {
	e.Errors = append(e.Errors, child)
}
