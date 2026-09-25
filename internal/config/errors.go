package config

import (
	"errors"
	"strings"
)

var ErrNilConfig = errors.New("config is nil")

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

// ==========================================================
// NEW CONFIG ERROR TREE
// ==========================================================

type NestedFieldErrorType int

const (
	Container NestedFieldErrorType = iota
	Incomplete
)

type FieldErrorType int

const (
	Missing FieldErrorType = iota
	Invalid
)

type ConfigError struct {
	Errors []error
}

func (e *ConfigError) AddIfNotEmpty(child NestedFieldError) {
	if len(child.Errors) > 0 {
		e.Errors = append(e.Errors, child)
	}
}

func (e *ConfigError) AddFieldErr(fieldName string) {
	e.Errors = append(e.Errors, FieldError{Field: fieldName})
}

func (e *ConfigError) IsEmpty() bool {
	return len(e.Errors) == 0
}

func (e ConfigError) Error() string {
	return "invalid config"
}

type FieldError struct {
	Field string
	Type  FieldErrorType
}

func (e FieldError) Error() string {
	return "missing config value: " + e.Field
}

type NestedFieldError struct {
	Field  string
	Type   NestedFieldErrorType
	Errors []error
}

func (e NestedFieldError) Error() string {
	return "config is missing values"
}

func (e *NestedFieldError) Add(child error) {
	e.Errors = append(e.Errors, child)
}

func (e *NestedFieldError) AddIfNotEmpty(child NestedFieldError) {
	if len(child.Errors) > 0 {
		e.Add(child)
	}
}

func (e *NestedFieldError) AddFieldErr(fieldName string) {
	e.Errors = append(e.Errors, FieldError{Field: fieldName})
}
