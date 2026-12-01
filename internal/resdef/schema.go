package resdef

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/resources"
)

// resourceSchema contains the keywords used by the embedded resource schema.
// Decoding it strictly makes a new keyword require explicit runtime support.
type resourceSchema struct {
	Dialect              string                     `json:"$schema"`
	ID                   string                     `json:"$id"`
	Title                string                     `json:"title"`
	Description          string                     `json:"description"`
	Type                 string                     `json:"type"`
	Const                *string                    `json:"const"`
	Enum                 []string                   `json:"enum"`
	Required             []string                   `json:"required"`
	Properties           map[string]*resourceSchema `json:"properties"`
	AdditionalProperties *bool                      `json:"additionalProperties"`
	Items                *resourceSchema            `json:"items"`
	MinItems             *int                       `json:"minItems"`
	MaxItems             *int                       `json:"maxItems"`
	MinLength            *int                       `json:"minLength"`
	MaxLength            *int                       `json:"maxLength"`
	Pattern              *regexp.Regexp             `json:"pattern"`
	Minimum              *float64                   `json:"minimum"`
	If                   *resourceSchema            `json:"if"`
	Then                 *resourceSchema            `json:"then"`
}

var loadResourceSchema = sync.OnceValues(func() (resourceSchema, error) {
	data, err := resources.SchemaResdefJSON()
	if err != nil {
		return resourceSchema{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var schema resourceSchema
	if err := dec.Decode(&schema); err != nil {
		return resourceSchema{}, fmt.Errorf("load embedded resource schema: %w", err)
	}
	return schema, nil
})

// DecodeAndValidate checks the resource JSON against the same embedded schema
// exported by the CLI before Go can substitute zero values or truncate arrays.
func DecodeAndValidate(data []byte, source string) (Resdef, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return Resdef{}, schemaDiagnostic(source, "", err.Error())
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Resdef{}, schemaDiagnostic(source, "", "expected one resource definition")
	}
	schema, err := loadResourceSchema()
	if err != nil {
		return Resdef{}, err
	}
	if value, err = schema.validate(value, source, ""); err != nil {
		return Resdef{}, err
	}
	normalized, err := json.Marshal(value)
	if err != nil {
		return Resdef{}, err
	}
	typed := json.NewDecoder(bytes.NewReader(normalized))
	typed.UseNumber()
	var doc Resdef
	if err := typed.Decode(&doc); err != nil {
		return Resdef{}, schemaDiagnostic(source, "", err.Error())
	}
	if strings.TrimSpace(doc.Name) == "" {
		return Resdef{}, schemaDiagnostic(source, "/name", "name must contain a non-whitespace character")
	}
	if files, ok := value.(map[string]any)["files"].([]any); ok {
		for i, file := range files {
			_, doc.Files[i].hasSize = file.(map[string]any)["size_bytes"]
		}
	}
	return doc, nil
}

func (s *resourceSchema) validate(value any, source, pointer string) (any, error) {
	fail := func(message string) (any, error) { return nil, schemaDiagnostic(source, pointer, message) }
	var valueType string
	switch v := value.(type) {
	case nil:
		valueType = "null"
	case bool:
		valueType = "boolean"
	case map[string]any:
		valueType = "object"
	case []any:
		valueType = "array"
	case string:
		valueType = "string"
	case json.Number:
		valueType = "number"
		if s.Type == "integer" {
			number, ok := integerNumber(v)
			if !ok {
				return fail("expected an integer in the supported range")
			}
			value, valueType = number, "integer"
		}
	}
	if s.Type != "" && s.Type != valueType {
		return fail("expected " + s.Type)
	}
	if s.Const != nil && value != *s.Const {
		return fail(fmt.Sprintf("expected %q", *s.Const))
	}
	if s.Enum != nil {
		item, ok := value.(string)
		if !ok || !slices.Contains(s.Enum, item) {
			return fail(fmt.Sprintf("expected one of %s", strings.Join(s.Enum, ", ")))
		}
	}
	switch v := value.(type) {
	case map[string]any:
		for _, key := range s.Required {
			if _, exists := v[key]; !exists {
				return nil, schemaDiagnostic(source, childPointer(pointer, key), "required property is missing")
			}
		}
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			field := childPointer(pointer, key)
			if sub := s.Properties[key]; sub != nil {
				checked, err := sub.validate(v[key], source, field)
				if err != nil {
					return nil, err
				}
				v[key] = checked
			} else if s.AdditionalProperties != nil && !*s.AdditionalProperties {
				return nil, schemaDiagnostic(source, field, "unknown property")
			}
		}
	case []any:
		if message := lengthError(len(v), s.MinItems, s.MaxItems, "items"); message != "" {
			return fail(message)
		}
		if s.Items != nil {
			for i, item := range v {
				checked, err := s.Items.validate(item, source, childPointer(pointer, strconv.Itoa(i)))
				if err != nil {
					return nil, err
				}
				v[i] = checked
			}
		}
	case string:
		if message := lengthError(utf8.RuneCountInString(v), s.MinLength, s.MaxLength, "characters"); message != "" {
			return fail(message)
		}
		if s.Pattern != nil && !s.Pattern.MatchString(v) {
			return fail(fmt.Sprintf("value does not match %s", s.Pattern))
		}
	case json.Number:
		if s.Minimum != nil {
			number, err := v.Float64()
			if err != nil {
				return fail("number is outside the supported range")
			}
			// JSON numbers can underflow to signed zero during conversion.
			if number < *s.Minimum || (*s.Minimum == 0 && number == 0 && negativeNonzero(v)) {
				return fail(fmt.Sprintf("expected a number of at least %g", *s.Minimum))
			}
		}
	}
	if s.If != nil && s.Then != nil {
		if _, err := s.If.validate(value, source, pointer); err == nil {
			return s.Then.validate(value, source, pointer)
		}
	}
	return value, nil
}

func lengthError(length int, min, max *int, unit string) string {
	if min != nil && length < *min {
		return fmt.Sprintf("expected at least %d %s", *min, unit)
	}
	if max != nil && length > *max {
		return fmt.Sprintf("expected at most %d %s", *max, unit)
	}
	return ""
}

var pointerEscapes = strings.NewReplacer("~", "~0", "/", "~1")

func childPointer(parent, key string) string {
	return parent + "/" + pointerEscapes.Replace(key)
}

func schemaDiagnostic(source, pointer, message string) error {
	code := "RESDEF_SCHEMA"
	switch {
	case pointer == "/id" || strings.HasSuffix(pointer, "/uuid"):
		code = "RESDEF_ID"
	case strings.HasPrefix(pointer, "/files/") && strings.HasSuffix(pointer, "/sha256"):
		code = "RESDEF_SHA256"
	case strings.HasPrefix(pointer, "/files/") && strings.HasSuffix(pointer, "/size_bytes"):
		code = "RESDEF_SIZE"
	case pointer == "/name":
		code = "RESDEF_NAME"
	case pointer == "/resdef_version":
		code = "RESDEF_VERSION"
	case pointer == "/kind":
		code = "RESDEF_KIND"
	case pointer == "/asset_type":
		code = "RESDEF_ASSET_TYPE"
	}
	return diag.ErrorList{{Code: code, Stage: "schema", Source: source, Pointer: pointer, Message: message}}
}

func negativeNonzero(number json.Number) bool {
	mantissa := strings.SplitN(strings.ToLower(string(number)), "e", 2)[0]
	return strings.HasPrefix(mantissa, "-") && strings.Trim(mantissa, "-0.") != ""
}

// JSON Schema accepts integers written with a decimal point or exponent.
// Normalize them exactly before decoding into Go's integer fields.
func integerNumber(number json.Number) (json.Number, bool) {
	mantissa, exponent, _ := strings.Cut(strings.ToLower(string(number)), "e")
	digits, negative := strings.CutPrefix(mantissa, "-")
	whole, fraction, _ := strings.Cut(digits, ".")
	digits = strings.TrimLeft(whole+fraction, "0")
	if digits == "" {
		return "0", true
	}
	shift := -len(fraction)
	if exponent != "" {
		exp, err := strconv.Atoi(exponent)
		// Bound the shift before allocating or adding. Greater shifts
		// cannot yield an integer that fits in a signed 64-bit field.
		if err != nil || exp < -len(digits) || exp > len(fraction)+19 {
			return "", false
		}
		shift += exp
	}
	if shift < 0 {
		split := len(digits) + shift
		if split <= 0 || strings.Trim(digits[split:], "0") != "" {
			return "", false
		}
		digits = digits[:split]
	} else {
		if len(digits)+shift > 19 {
			return "", false
		}
		digits += strings.Repeat("0", shift)
	}
	if negative {
		digits = "-" + digits
	}
	_, err := strconv.ParseInt(digits, 10, 64)
	return json.Number(digits), err == nil
}
