package main

import (
	"strings"
	"testing"
)

func TestBincoPayload(t *testing.T) {
	t.Parallel()
	tests := []struct {
		comment string
		payload string
		ok      bool
	}{
		{comment: "//binco:wire", payload: "wire", ok: true},
		{comment: "// binco:wire", payload: "wire", ok: true},
		{comment: "//   binco: type=03 ; typed ", payload: "type=03 ; typed", ok: true},
		{comment: "//binco:", payload: "", ok: true},
		{comment: "// plain comment", ok: false},
		{comment: "// binco wire", ok: false},
		{comment: "//binco", ok: false},
		{comment: "/*binco:wire*/", ok: false},
	}
	for _, tt := range tests {
		payload, ok := bincoPayload(tt.comment)
		if ok != tt.ok || payload != tt.payload {
			t.Errorf("bincoPayload(%q) = %q, %v; want %q, %v", tt.comment, payload, ok, tt.payload, tt.ok)
		}
	}
}

func TestParseDirective(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		want []param
	}{
		{
			name: "empty",
			text: "  ;; ",
			want: nil,
		},
		{
			name: "flags and values",
			text: "wire;type=03;typed;",
			want: []param{
				{Flag: "wire"},
				{Key: "type", Value: "03"},
				{Flag: "typed"},
			},
		},
		{
			name: "spaces around separators",
			text: " wire ; type = 03 ",
			want: []param{
				{Flag: "wire"},
				{Key: "type", Value: "03"},
			},
		},
		{
			name: "value keeps commas and punctuation",
			text: "impls=A,B[x],C;import=example.com/a:pkg",
			want: []param{
				{Key: "impls", Value: "A,B[x],C"},
				{Key: "import", Value: "example.com/a:pkg"},
			},
		},
		{
			name: "split on the first equals only",
			text: "validator=a==b",
			want: []param{{Key: "validator", Value: "a==b"}},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseDirective(tt.text)
			if err != nil {
				t.Fatalf("parseDirective(%q): %v", tt.text, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("parseDirective(%q) = %#v; want %#v", tt.text, got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("param %d = %#v; want %#v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestParseDirectiveErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		text string
		want string
	}{
		{"wire;;=x", "invalid directive key"},
		{"Wire", "invalid directive flag"},
		{"-x=1", "invalid directive key"},
		{"validator=", "empty value"},
		{"validator=two words", "contains whitespace"},
		{"9lives", "invalid directive flag"},
	}
	for _, tt := range tests {
		_, err := parseDirective(tt.text)
		if err == nil {
			t.Errorf("parseDirective(%q) = nil error; want %q", tt.text, tt.want)
			continue
		}
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("parseDirective(%q) error = %v; want it to contain %q", tt.text, err, tt.want)
		}
	}
}

func TestValidateParams(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		sc     scope
		params []param
		want   string
	}{
		{
			name:   "package scope accepts documented keys",
			sc:     scopePackage,
			params: []param{{Flag: "wire"}, {Flag: "string"}, {Key: "path", Value: "a/b"}, {Key: "import", Value: "a"}},
		},
		{
			name:   "type scope accepts documented keys",
			sc:     scopeType,
			params: []param{{Flag: "underlyingtime"}, {Flag: "string"}, {Key: "serializer", Value: "A"}},
		},
		{
			name:   "field scope accepts type options",
			sc:     scopeField,
			params: []param{{Flag: "ignore"}, {Key: "time", Value: "milli"}},
		},
		{
			name:   "unknown flag",
			sc:     scopeField,
			params: []param{{Flag: "wire"}},
			want:   `unknown field flag "wire"`,
		},
		{
			name:   "unknown key",
			sc:     scopePackage,
			params: []param{{Key: "type", Value: "1"}},
			want:   `unknown package key "type"`,
		},
		{
			name:   "duplicate key",
			sc:     scopeType,
			params: []param{{Key: "serializer", Value: "A"}, {Key: "serializer", Value: "B"}},
			want:   `duplicate type key "serializer"`,
		},
		{
			name:   "duplicate through an alias",
			sc:     scopeType,
			params: []param{{Key: "num", Value: "varint"}, {Key: "numenc", Value: "fixed"}},
			want:   `duplicate type key "numenc"`,
		},
		{
			name:   "repeatable key",
			sc:     scopePackage,
			params: []param{{Key: "import", Value: "a"}, {Key: "import", Value: "b"}},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := validateParams(tt.sc, tt.params)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("validateParams: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateParams = nil error; want %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("validateParams error = %v; want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestValidateParamsCanonicalizesAliases(t *testing.T) {
	t.Parallel()
	got, err := validateParams(scopeField, []param{
		{Key: "numenc", Value: "fixed"},
		{Key: "len", Value: "varint"},
		{Key: "lenval", Value: "checkLen"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []param{
		{Key: "num", Value: "fixed"},
		{Key: "lenenc", Value: "varint"},
		{Key: "lenvalidator", Value: "checkLen"},
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("param %d = %#v; want %#v", i, got[i], want[i])
		}
	}
}

func TestSplitList(t *testing.T) {
	t.Parallel()
	got := splitList("A, B,,C[x],")
	want := []string{"A", "B", "C[x]"}
	if len(got) != len(want) {
		t.Fatalf("splitList = %#v; want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %q; want %q", i, got[i], want[i])
		}
	}
}
