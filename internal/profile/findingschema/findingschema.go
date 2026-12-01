// Package findingschema validates mischief finding documents against the
// versioned JSON Schema shipped at catalog/profiles/finding-schema.v1.json.
//
// The finding (internal/profile/finding.go) is the whole contract with the
// agent on the other end. This package pins that contract to the schema so
// the two cannot drift: findings produced by the REAL emitter shape validate,
// malformed documents refuse, and the closed cause_class vocabulary stays
// closed.
//
// The validation is a minimal structural validator (required fields, types,
// enums, const) covering the constraints the schema declares — the same
// vocabulary the internal/profile schema gate has always enforced, extracted
// here so the CLI tests (cmd/mischief) can run the identical gate without an
// ambient python+jsonschema dependency that no clean machine is promised to
// have. No third-party JSON Schema dependency is added to go.mod.
package findingschema

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// SchemaRelPath is the shipped schema document's path relative to the repo
// root.
const SchemaRelPath = "catalog/profiles/finding-schema.v1.json"

// draft7 is the JSON Schema dialect the shipped document declares.
const draft7 = "http://json-schema.org/draft-07/schema#"

// RepoRoot walks up from start until a directory holding a go.mod is found —
// that is the repo root (the same ancestor-walk pattern internal/catalog
// uses). It returns start itself when the walk hits the filesystem root
// without a go.mod; callers that need a hard guarantee should stat the joined
// schema path (Load does).
func RepoRoot(start string) string {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return start
		}
		dir = parent
	}
}

// SchemaPath resolves the shipped finding schema document from the repo root
// found by walking up from the process working directory. Any package inside
// the repo (internal/profile, cmd/mischief, ...) resolves the same document.
func SchemaPath() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getwd: %w", err)
	}
	return filepath.Join(RepoRoot(wd), SchemaRelPath), nil
}

// Load resolves and loads the shipped finding schema document, pinning its
// draft and root type: a rewrite that silently changes either would change
// what the schema is allowed to say about itself.
func Load() (map[string]any, error) {
	path, err := SchemaPath()
	if err != nil {
		return nil, err
	}
	return LoadFrom(path)
}

// LoadFrom reads the schema document at path into generic JSON values and
// pins its draft (draft-07) and root type (object).
func LoadFrom(path string) (map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read finding schema: %w", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("parse finding schema: %w", err)
	}
	if s, _ := doc["$schema"].(string); s != draft7 {
		return nil, fmt.Errorf("finding schema $schema = %q, want draft-07", s)
	}
	if s, _ := doc["type"].(string); s != "object" {
		return nil, fmt.Errorf("finding schema root type = %v, want object", doc["type"])
	}
	return doc, nil
}

// jsonEqual is reflect.DeepEqual over the generic-decoded values both sides
// (schema enums and instances) are already stored as; it exists only to name
// the intent at call sites.
func jsonEqual(a, b any) bool {
	return reflect.DeepEqual(a, b)
}

// Validate checks v against doc (a draft-07 schema document decoded into
// generic values) and returns every violation it can see. It covers the
// constraint vocabulary the finding schema uses: $ref (into "definitions"),
// type, const, enum, required, properties and items. Anything else in the
// schema is prose for human readers and is not enforced here.
func Validate(doc map[string]any, v any) []string {
	root := doc
	var walk func(sch any, v any, path string) []string
	walk = func(sch any, v any, path string) []string {
		var errs []string
		s, ok := sch.(map[string]any)
		if !ok {
			return errs
		}
		// $ref: resolve "#/definitions/<name>" against the root document.
		if ref, ok := s["$ref"].(string); ok {
			name := strings.TrimPrefix(ref, "#/definitions/")
			target, ok := root["definitions"].(map[string]any)[name]
			if !ok {
				return []string{fmt.Sprintf("%s: schema $ref %q does not resolve", path, ref)}
			}
			return walk(target, v, path)
		}
		// type: our schema only uses the string form (object, array, string,
		// integer, boolean).
		if t, ok := s["type"].(string); ok {
			var pass bool
			switch t {
			case "string":
				_, pass = v.(string)
			case "boolean":
				_, pass = v.(bool)
			case "integer":
				f, ok := v.(float64)
				pass = ok && f == math.Trunc(f)
			case "object":
				_, pass = v.(map[string]any)
			case "array":
				_, pass = v.([]any)
			default:
				pass = true // unconstrained by this validator
			}
			if !pass {
				errs = append(errs, fmt.Sprintf("%s: type %s, want %s", path, jsonTypeName(v), t))
			}
		}
		// const.
		if c, ok := s["const"]; ok && !jsonEqual(c, v) {
			errs = append(errs, fmt.Sprintf("%s: %v, want const %v", path, v, c))
		}
		// enum.
		if list, ok := s["enum"].([]any); ok {
			found := false
			for _, e := range list {
				if jsonEqual(e, v) {
					found = true
					break
				}
			}
			if !found {
				errs = append(errs, fmt.Sprintf("%s: %v not in enum %v", path, v, list))
			}
		}
		// object: required keys + per-property recursion.
		obj, isObj := v.(map[string]any)
		if isObj {
			if req, hasReq := s["required"]; hasReq {
				for _, r := range req.([]any) {
					name, ok := r.(string)
					if !ok {
						continue
					}
					if _, present := obj[name]; !present {
						errs = append(errs, fmt.Sprintf("%s: missing required field %q", path, name))
					}
				}
			}
			if props, ok := s["properties"].(map[string]any); ok {
				for name, psch := range props {
					if pv, present := obj[name]; present {
						errs = append(errs, walk(psch, pv, path+"."+name)...)
					}
				}
			}
		}
		// array: per-item recursion.
		if items, ok := s["items"].(map[string]any); ok {
			if arr, isArr := v.([]any); isArr {
				for i, iv := range arr {
					errs = append(errs, walk(items, iv, fmt.Sprintf("%s[%d]", path, i))...)
				}
			}
		}
		return errs
	}
	return walk(root, v, "finding")
}

// ValidateJSON decodes ONE JSON document from b and validates it against doc.
// A decode failure is an error (the caller asked to validate a document);
// schema violations are the returned error list.
func ValidateJSON(doc map[string]any, b []byte) ([]string, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("decode instance: %w", err)
	}
	return Validate(doc, v), nil
}

func jsonTypeName(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	default:
		return fmt.Sprintf("%T", v)
	}
}
