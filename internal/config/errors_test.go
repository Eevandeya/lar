package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func fieldPtr(name string, err error, children ...FieldError) *FieldError {

	return &FieldError{
		Field:  name,
		Err:    err,
		Errors: children,
	}
}

func field(name string, err error, children ...FieldError) FieldError {

	return FieldError{
		Field:  name,
		Err:    err,
		Errors: children,
	}
}

func configErr(fields ...FieldError) *ConfigError {
	return &ConfigError{Errors: fields}
}

func split(str string) []string {
	return strings.Split(str, ".")
}

func TestFind(t *testing.T) {
	tree1Leaf := configErr(
		field("server", ErrInvalidSection),
	)
	tree1Deep := configErr(
		field("server", ErrInvalidSection),
		field("machines", ErrInvalidSection),
	)
	tree2Deep := configErr(
		field("server", ErrInvalidSection,
			field("secret", ErrEmptyValue),
			field("port", ErrInvalidValue),
			field("host", ErrMissing),
		),
		field("machines", ErrInvalidSection),
	)
	tree3Deep := configErr(
		field("server", ErrInvalidSection,
			field("secret", ErrEmptyValue),
			field("port", ErrInvalidValue),
			field("host", ErrMissing),
			field("tls", ErrIncompleteSection,
				field("cert-file", ErrMissing),
			),
		),
		field("machines", ErrInvalidSection,
			field("pc1", ErrInvalidSection,
				field("address", ErrMissing),
				field("mac", ErrInvalidValue),
			),
		),
	)

	tests := []struct {
		name       string
		treePtr    *ConfigError
		path       []string
		wantOk     bool
		wantParent *FieldError
	}{
		{
			name:       "nil tree pointer",
			treePtr:    nil,
			path:       split("server.secret"),
			wantOk:     false,
			wantParent: nil,
		},
		{
			name:       "empty path",
			treePtr:    tree3Deep,
			path:       split(""),
			wantOk:     false,
			wantParent: nil,
		},
		{
			name:       "nil tree pointer and empty path",
			treePtr:    nil,
			path:       split(""),
			wantOk:     false,
			wantParent: nil,
		},
		{
			name:       "empty tree",
			treePtr:    &ConfigError{},
			path:       split("server.secret"),
			wantOk:     false,
			wantParent: nil,
		},
		{
			name:       "1 leaf tree fail",
			treePtr:    tree1Leaf,
			path:       split("machines"),
			wantOk:     false,
			wantParent: nil,
		},
		{
			name:       "1 leaf tree success",
			treePtr:    tree1Leaf,
			path:       split("server"),
			wantOk:     true,
			wantParent: nil,
		},
		{
			name:       "1 deep tree fail",
			treePtr:    tree1Deep,
			path:       split("database"),
			wantOk:     false,
			wantParent: nil,
		},
		{
			name:       "1 deep tree success",
			treePtr:    tree1Deep,
			path:       split("machines"),
			wantOk:     true,
			wantParent: nil,
		},
		{
			name:       "2 deep tree fail",
			treePtr:    tree2Deep,
			path:       split("server.connections"),
			wantOk:     false,
			wantParent: &tree2Deep.Errors[0],
		},
		{
			name:       "2 deep tree success",
			treePtr:    tree2Deep,
			path:       split("server.host"),
			wantOk:     true,
			wantParent: &tree2Deep.Errors[0],
		},
		{
			name:       "3 deep tree fail",
			treePtr:    tree3Deep,
			path:       split("server.tls.key-file"),
			wantOk:     false,
			wantParent: &tree3Deep.Errors[0].Errors[3],
		},
		{
			name:       "3 deep tree success",
			treePtr:    tree3Deep,
			path:       split("machines.pc1.address"),
			wantOk:     true,
			wantParent: &tree3Deep.Errors[1].Errors[0],
		},
		{
			name:       "missing first path segment",
			treePtr:    tree3Deep,
			path:       split("gateway.tls.cert-file"),
			wantOk:     false,
			wantParent: nil,
		},
		{
			name:       "missing intermediate path segment",
			treePtr:    tree3Deep,
			path:       split("server.https.cert-file"),
			wantOk:     false,
			wantParent: &tree3Deep.Errors[0],
		},
		{
			name:       "path longer than tree",
			treePtr:    tree3Deep,
			path:       split("server.tls.cert-file.path"),
			wantOk:     false,
			wantParent: &tree3Deep.Errors[0].Errors[3].Errors[0],
		},
		{
			name:       "empty path segment",
			treePtr:    tree3Deep,
			path:       split("server..cert-file.path"),
			wantOk:     false,
			wantParent: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, parent := find(tt.treePtr, tt.path)
			require.Equal(t, tt.wantOk, ok)
			require.Equal(t, tt.wantParent, parent)
		})
	}
}

func TestMerge(t *testing.T) {
	t.Run("merge trees", func(t *testing.T) {
		tests := []struct {
			name       string
			targetTree ConfigError
			otherTree  ConfigError
			wantTarget ConfigError
		}{
			{
				name:       "empty trees",
				targetTree: *configErr(),
				otherTree:  *configErr(),
				wantTarget: *configErr(),
			},
			{
				name:       "add root leaf",
				targetTree: *configErr(),
				otherTree: *configErr(
					field("server", ErrInvalidSection),
				),
				wantTarget: *configErr(
					field("server", ErrInvalidSection),
				),
			},
			{
				name:       "add root subtree",
				targetTree: *configErr(),
				otherTree: *configErr(
					field("server", ErrInvalidSection,
						field("secret", ErrEmptyValue),
						field("port", ErrInvalidValue),
						field("tls", ErrInvalidSection,
							field("key-file", ErrEmptyValue),
						),
					),
				),
				wantTarget: *configErr(
					field("server", ErrInvalidSection,
						field("secret", ErrEmptyValue),
						field("port", ErrInvalidValue),
						field("tls", ErrInvalidSection,
							field("key-file", ErrEmptyValue),
						),
					),
				),
			},
			{
				name: "add nested leaf",
				targetTree: *configErr(
					field("server", ErrInvalidSection,
						field("secret", ErrMissing),
						field("tls", ErrIncompleteSection,
							field("key-file", ErrMissing),
						),
					),
				),
				otherTree: *configErr(
					field("server", ErrInvalidSection,
						field("tls", ErrInvalidSection,
							field("cert-file", ErrEmptyValue),
						),
					),
				),
				wantTarget: *configErr(
					field("server", ErrInvalidSection,
						field("secret", ErrMissing),
						field("tls", ErrIncompleteSection,
							field("key-file", ErrMissing),
							field("cert-file", ErrEmptyValue),
						),
					),
				),
			},
			{
				name: "add nested subtree",
				targetTree: *configErr(
					field("server", ErrInvalidSection,
						field("secret", ErrMissing),
					),
					field("machines", ErrInvalidSection,
						field("pc1", ErrInvalidSection,
							field("address", ErrMissing),
						),
					),
				),
				otherTree: *configErr(
					field("machines", ErrInvalidSection,
						field("pc2", ErrInvalidSection,
							field("address", ErrInvalidFormat),
							field("ssh", ErrInvalidSection,
								field("user", ErrEmptyValue),
							),
						),
					),
				),
				wantTarget: *configErr(
					field("server", ErrInvalidSection,
						field("secret", ErrMissing),
					),
					field("machines", ErrInvalidSection,
						field("pc1", ErrInvalidSection,
							field("address", ErrMissing),
						),
						field("pc2", ErrInvalidSection,
							field("address", ErrInvalidFormat),
							field("ssh", ErrInvalidSection,
								field("user", ErrEmptyValue),
							),
						),
					),
				),
			},
			{
				name: "preserve root leaf error",
				targetTree: *configErr(
					field("server", ErrMissing),
				),
				otherTree: *configErr(
					field("server", ErrInvalidSection),
				),
				wantTarget: *configErr(
					field("server", ErrMissing),
				),
			},
			{
				name: "preserve subtree leaf error",
				targetTree: *configErr(
					field("server", ErrInvalidSection,
						field("port", ErrMissing),
						field("broadcast", nil),
					),
				),
				otherTree: *configErr(
					field("server", ErrInvalidSection,
						field("port", ErrInvalidValue),
						field("broadcast", ErrInvalidValue),
					),
				),
				wantTarget: *configErr(
					field("server", ErrInvalidSection,
						field("port", ErrMissing),
						field("broadcast", nil),
					),
				),
			},
			{
				name: "merge mixed subtree",
				targetTree: *configErr(
					field("server", ErrInvalidSection,
						field("port", ErrMissing),
						field("tls", ErrIncompleteSection,
							field("key-file", ErrEmptyValue),
						),
					),
				),
				otherTree: *configErr(
					field("server", ErrInvalidSection,
						field("port", ErrInvalidValue),
						field("tls", ErrInvalidSection,
							field("key-file", ErrEmptyValue),
							field("cert-file", ErrInvalidValue),
						),
					),
				),
				wantTarget: *configErr(
					field("server", ErrInvalidSection,
						field("port", ErrMissing),
						field("tls", ErrIncompleteSection,
							field("key-file", ErrEmptyValue),
							field("cert-file", ErrInvalidValue),
						),
					),
				),
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tt.targetTree.Merge(&tt.otherTree)
				require.Equal(t, tt.wantTarget, tt.targetTree)
			})
		}
	})

	t.Run("nil receivers", func(t *testing.T) {
		tree1 := configErr(field("server", ErrInvalidSection))
		tree2 := configErr(field("server", ErrInvalidSection))

		t.Run("nil receiver", func(t *testing.T) {
			var target *ConfigError
			target.Merge(tree1)
			require.Nil(t, target)
		})

		t.Run("nil other", func(t *testing.T) {
			tree1.Merge(nil)
			require.Equal(t, tree2, tree1)
		})

		t.Run("nil receiver and other", func(t *testing.T) {
			var target *ConfigError
			target.Merge(nil)
			require.Nil(t, target)
		})
	})

	t.Run("idempotence", func(t *testing.T) {
		tree1 := configErr(
			field("server", ErrInvalidSection,
				field("broadcast", ErrInvalidValue),
				field("arp-interface", ErrMissing),
			),
			field("machines", ErrInvalidSection,
				field("pc1", ErrInvalidSection,
					field("ssh", ErrIncompleteSection,
						field("user", ErrMissing),
					),
				),
			),
		)
		tree2 := configErr(
			field("server", ErrInvalidSection,
				field("broadcast", ErrMissing),
				field("arp-interface", ErrInvalidFormat),
				field("tls", ErrIncompleteSection,
					field("cert-file", ErrMissing),
				),
			),
			field("machines", ErrInvalidSection,
				field("pc1", ErrInvalidSection,
					field("ssh", ErrInvalidSection,
						field("user", ErrInvalidFormat),
					),
				),
				field("pc2", ErrInvalidSection,
					field("address", ErrMissing),
				),
			),
		)

		want := configErr(
			field("server", ErrInvalidSection,
				field("broadcast", ErrInvalidValue),
				field("arp-interface", ErrMissing),
				field("tls", ErrIncompleteSection,
					field("cert-file", ErrMissing),
				),
			),
			field("machines", ErrInvalidSection,
				field("pc1", ErrInvalidSection,
					field("ssh", ErrIncompleteSection,
						field("user", ErrMissing),
					),
				),
				field("pc2", ErrInvalidSection,
					field("address", ErrMissing),
				),
			),
		)

		tree1.Merge(tree2)
		require.Equal(t, want, tree1)
		tree1.Merge(tree2)
		require.Equal(t, want, tree1)
	})
}
