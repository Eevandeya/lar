package config

import (
	"fmt"
	"strings"
)

type TLSConfigErrorType int

const (
	CertificatePathMissing TLSConfigErrorType = iota
	PrivateKeyPathMissing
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

type IncompleteTLSConfigErr []string

func (e IncompleteTLSConfigErr) Error() string {
	if len(e) < 1 {
		return "tls config is incomplete"
	}
	return "tls config missing values: " + strings.Join(e, ", ")
}

type IncompleteSSHConfigErr struct {
	Machine       string
	MissingValues []string
}

func (e IncompleteSSHConfigErr) Error() string {
	if len(e.MissingValues) < 1 {
		return fmt.Sprintf("ssh config of machine '%s' is incomplete", e.Machine)
	}
	return fmt.Sprintf(
		"ssh config of machine '%s' missing values: %s",
		e.Machine, strings.Join(e.MissingValues, ", "))
}

type NoCapabilitiesErr struct {
	Machine string
}

func (e NoCapabilitiesErr) Error() string {
	return fmt.Sprintf("machine '%s' has no capabilities", e.Machine)
}

type MissingConfigValuesErr []string

func (e MissingConfigValuesErr) Error() string {
	if len(e) < 1 {
		return "missing mandatory values in config"
	}
	return "missing mandatory values in config: " + strings.Join(e, ", ")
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

type ConfigError struct {
	Errors []error
}

func (e ConfigError) AddIfNotEmpty(child NestedFieldError) {
	if len(child.Errors) > 0 {
		e.Errors = append(e.Errors, child)
	}
}

func (e ConfigError) AddFieldErr(fieldName string) {
	e.Errors = append(e.Errors, FieldError{Field: fieldName})
}

func (e ConfigError) Error() string {
	return "invalid config"
}

type FieldError struct {
	Field string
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

func (e NestedFieldError) Add(child error) {
	e.Errors = append(e.Errors, child)
}

func (e NestedFieldError) AddIfNotEmpty(child NestedFieldError) {
	if len(child.Errors) > 0 {
		e.Add(child)
	}
}

func (e NestedFieldError) AddFieldErr(fieldName string) {
	e.Errors = append(e.Errors, FieldError{Field: fieldName})
}
