package proroots

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// TypedTool pairs a schema-inferred ClientToolDef with a strongly-typed Go
// handler. Build one with [NewTypedTool].
type TypedTool struct {
	Def     ClientToolDef
	Handler ToolHandler
}

// NewTypedTool builds a client tool whose JSON Schema is derived automatically
// from Go struct type In (`json`, `desc`, and `enum` tags) and whose handler
// receives a decoded In value.
func NewTypedTool[In any](name, description string, fn func(ctx context.Context, in In) (string, error)) TypedTool {
	return TypedTool{
		Def: ClientToolDef{
			Name:        name,
			Description: description,
			Schema:      SchemaFor[In](),
		},
		Handler: func(ctx context.Context, raw map[string]any) (string, error) {
			var decoded In
			if raw != nil {
				b, err := json.Marshal(raw)
				if err != nil {
					return "", fmt.Errorf("encode tool input: %w", err)
				}
				if err := json.Unmarshal(b, &decoded); err != nil {
					return "", fmt.Errorf("decode tool input for %s: %w", name, err)
				}
			}
			return fn(ctx, decoded)
		},
	}
}

// SchemaFor derives a JSON Schema object from Go type T using reflection.
// Struct fields support standard `json:"name,omitempty"` tags plus optional
// `desc:"..."` and `enum:"a,b,c"` tags.
func SchemaFor[T any]() map[string]any {
	var zero T
	t := reflect.TypeOf(zero)
	if t == nil {
		return map[string]any{"type": "object"}
	}
	return schemaFromType(t)
}

// DecodeStructured decodes TurnResult.StructuredOutput (or TurnResult.Text when
// the server omitted structured_output) into Go type T.
func DecodeStructured[T any](res TurnResult) (T, error) {
	var out T
	raw := res.StructuredOutput
	if len(raw) == 0 {
		raw = []byte(strings.TrimSpace(res.Text))
	}
	if len(raw) == 0 {
		return out, fmt.Errorf("proroots: turn result contains no structured output")
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("proroots: decode structured output: %w", err)
	}
	return out, nil
}

func schemaFromType(t reflect.Type) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{
			"type":  "array",
			"items": schemaFromType(t.Elem()),
		}
	case reflect.Map:
		return map[string]any{
			"type":                 "object",
			"additionalProperties": schemaFromType(t.Elem()),
		}
	case reflect.Struct:
		props := make(map[string]any, t.NumField())
		var req []string
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			parts := strings.Split(tag, ",")
			name := parts[0]
			if name == "" {
				name = f.Name
			}
			omitempty := false
			for _, opt := range parts[1:] {
				if opt == "omitempty" {
					omitempty = true
				}
			}
			fieldSchema := schemaFromType(f.Type)
			if desc := f.Tag.Get("desc"); desc != "" {
				fieldSchema["description"] = desc
			}
			if enumTag := f.Tag.Get("enum"); enumTag != "" {
				vals := strings.Split(enumTag, ",")
				enumList := make([]any, 0, len(vals))
				for _, v := range vals {
					if trimmed := strings.TrimSpace(v); trimmed != "" {
						enumList = append(enumList, trimmed)
					}
				}
				if len(enumList) > 0 {
					fieldSchema["enum"] = enumList
				}
			}
			props[name] = fieldSchema
			if !omitempty && f.Type.Kind() != reflect.Pointer {
				req = append(req, name)
			}
		}
		out := map[string]any{
			"type":       "object",
			"properties": props,
		}
		if len(req) > 0 {
			out["required"] = req
		}
		return out
	default:
		return map[string]any{"type": "object"}
	}
}
