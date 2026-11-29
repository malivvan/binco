package main

import (
	"fmt"
	"strings"
	"unicode"
)

// directivePrefix is what follows the "//" of a line comment.
const directivePrefix = "binco:"

// param is one parameter of a //binco: directive.
//
// A bare flag has Flag set and Key empty; a key/value parameter has Key and
// Value set. The parser keeps the raw spelling so the scope validator can name
// the offending key in its error.
type param struct {
	Key   string
	Flag  string
	Value string
}

// params is an ordered parameter list produced by parseDirective.
type params []param

// scope is where a directive is attached.
type scope int

const (
	scopePackage scope = iota
	scopeType
	scopeField
)

func (s scope) String() string {
	switch s {
	case scopePackage:
		return "package"
	case scopeType:
		return "type"
	case scopeField:
		return "field"
	default:
		return "unknown"
	}
}

// allowedFlags lists the bare flags each scope accepts.
var allowedFlags = map[scope]map[string]bool{
	scopePackage: {
		"stream": true, "unsafe": true, "hybrid": true,
	},
	scopeType: {
		"stream": true, "unsafe": true, "hybrid": true,
		"interface": true, "versioned": true, "typed": true,
		"register": true, "marshaller": true, "underlyingtime": true,
	},
	scopeField: {
		"ignore": true,
	},
}

// allowedKeys lists the key/value parameters each scope accepts, by canonical
// key. Keys whose value may be given more than once are in repeatableKeys.
var allowedKeys = map[scope]map[string]bool{
	scopePackage: {
		"path": true, "package": true,
		"import": true, "any": true, "anydefined": true,
		"validator": true, "num": true, "lenenc": true,
		"lenvalidator": true, "elemvalidator": true, "keyvalidator": true,
		"time": true, "typehash": true,
	},
	scopeType: {
		"serializer": true, "typeid": true, "validator": true,
		"num": true, "lenenc": true, "lenvalidator": true,
		"elemvalidator": true, "keyvalidator": true, "time": true,
		"underlyingtime": true, "impls": true, "definedimpls": true,
		"versions": true, "instances": true,
	},
	scopeField: {
		"validator": true, "num": true, "lenenc": true,
		"lenvalidator": true, "elemvalidator": true, "keyvalidator": true,
		"time": true,
	},
}

// repeatableKeys may appear more than once in one directive group; every other
// key is a single-value setting.
var repeatableKeys = map[string]bool{
	"import": true, "any": true, "anydefined": true,
	"impls": true, "definedimpls": true, "versions": true, "instances": true,
}

// keyAliases maps the accepted spellings to the canonical key.
var keyAliases = map[string]string{
	"numenc":  "num",
	"len":     "lenenc",
	"lenval":  "lenvalidator",
	"elemval": "elemvalidator",
	"keyval":  "keyvalidator",
}

// canonicalKey returns the canonical spelling of key and whether it was known
// to the alias table.
func canonicalKey(key string) string {
	if c, ok := keyAliases[key]; ok {
		return c
	}
	return key
}

// isDirectiveIdent reports whether s is a lowercase directive identifier.
func isDirectiveIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z':
		case c >= '0' && c <= '9' && i > 0:
		default:
			return false
		}
	}
	return true
}

// bincoPayload reports whether a //-comment is a binco directive and returns
// the trimmed payload after the prefix. Both "//binco:…" and "// binco:…" are
// accepted.
func bincoPayload(comment string) (string, bool) {
	if !strings.HasPrefix(comment, "//") {
		return "", false
	}
	text := strings.TrimLeft(comment[len("//"):], " \t")
	if !strings.HasPrefix(text, directivePrefix) {
		return "", false
	}
	return strings.TrimSpace(text[len(directivePrefix):]), true
}

// parseDirective splits a directive payload into parameters.
//
// Parameters are separated by ';'; a trailing ';' and empty parameters are
// ignored. A parameter is either a bare lowercase identifier or key=value,
// split on the first '='. A value may not contain whitespace.
func parseDirective(text string) (params, error) {
	var out params
	for _, raw := range strings.Split(text, ";") {
		item := strings.TrimSpace(raw)
		if item == "" {
			continue
		}
		i := strings.IndexByte(item, '=')
		if i < 0 {
			if !isDirectiveIdent(item) {
				return nil, fmt.Errorf("invalid directive flag %q", item)
			}
			out = append(out, param{Flag: item})
			continue
		}
		key := strings.TrimSpace(item[:i])
		val := strings.TrimSpace(item[i+1:])
		if !isDirectiveIdent(key) {
			return nil, fmt.Errorf("invalid directive key %q", key)
		}
		if val == "" {
			return nil, fmt.Errorf("directive key %q has an empty value", key)
		}
		if strings.IndexFunc(val, unicode.IsSpace) >= 0 {
			return nil, fmt.Errorf("directive value %q contains whitespace", val)
		}
		out = append(out, param{Key: key, Value: val})
	}
	return out, nil
}

// validateParams checks a parameter list against a scope: unknown keys and
// flags, duplicated single-value keys and empty lists are rejected. It returns
// the canonical spellings of the keys so later stages do not repeat the alias
// table.
func validateParams(sc scope, ps params) (params, error) {
	flags := allowedFlags[sc]
	keys := allowedKeys[sc]
	seen := make(map[string]bool, len(ps))
	out := make(params, 0, len(ps))
	for _, p := range ps {
		if p.Flag != "" {
			if !flags[p.Flag] {
				return nil, fmt.Errorf("unknown %s flag %q", sc, p.Flag)
			}
			if !seen[p.Flag] {
				seen[p.Flag] = true
				out = append(out, p)
			}
			continue
		}
		key := canonicalKey(p.Key)
		if !keys[key] {
			return nil, fmt.Errorf("unknown %s key %q", sc, p.Key)
		}
		if seen[key] && !repeatableKeys[key] {
			return nil, fmt.Errorf("duplicate %s key %q", sc, p.Key)
		}
		seen[key] = true
		out = append(out, param{Key: key, Value: p.Value})
	}
	return out, nil
}

// get returns the value of a key. The caller has already validated the scope,
// so a missing key is reported as false rather than an error.
func (ps params) get(key string) (string, bool) {
	for _, p := range ps {
		if p.Key == key {
			return p.Value, true
		}
	}
	return "", false
}

// getAll returns every value of a repeatable key, in order.
func (ps params) getAll(key string) []string {
	var out []string
	for _, p := range ps {
		if p.Key == key {
			out = append(out, p.Value)
		}
	}
	return out
}

// has reports whether a bare flag is present.
func (ps params) has(flag string) bool {
	for _, p := range ps {
		if p.Flag == flag {
			return true
		}
	}
	return false
}

// splitList splits a comma-separated directive value, trimming each entry and
// dropping empty ones.
func splitList(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
