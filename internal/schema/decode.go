package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrInvalid = errors.New("invalid schema")

type Error struct {
	Field string
	Rule  string
}

func (e *Error) Error() string {
	if e.Field == "" {
		return "schema: " + e.Rule
	}
	return fmt.Sprintf("schema: %s: %s", e.Field, e.Rule)
}

func (e *Error) Unwrap() error { return ErrInvalid }

func Reject(field, rule string) error { return &Error{Field: field, Rule: rule} }

func Decode[T any](data []byte, target *T) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return Reject("$", "document is empty")
	}
	if err := rejectDuplicateKeys(data); err != nil {
		return err
	}
	if err := inspectSecurity(data); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode document: %w", err)
	}
	if err := requireEOF(decoder); err != nil {
		return err
	}
	return nil
}

func rejectDuplicateKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := walkValue(decoder, "$", make(map[string]struct{})); err != nil {
		return err
	}
	return requireEOF(decoder)
}

func walkValue(decoder *json.Decoder, path string, _ map[string]struct{}) error {
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	delimiter, isDelimiter := token.(json.Delim)
	if !isDelimiter {
		return nil
	}
	switch delimiter {
	case '{':
		keys := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return fmt.Errorf("decode %s key: %w", path, err)
			}
			key, ok := keyToken.(string)
			if !ok {
				return Reject(path, "object key is not a string")
			}
			if _, exists := keys[key]; exists {
				return Reject(path+"."+key, "duplicate field")
			}
			keys[key] = struct{}{}
			if err := walkValue(decoder, path+"."+key, keys); err != nil {
				return err
			}
		}
		if _, err := decoder.Token(); err != nil {
			return fmt.Errorf("close %s object: %w", path, err)
		}
	case '[':
		index := 0
		for decoder.More() {
			if err := walkValue(decoder, fmt.Sprintf("%s[%d]", path, index), nil); err != nil {
				return err
			}
			index++
		}
		if _, err := decoder.Token(); err != nil {
			return fmt.Errorf("close %s array: %w", path, err)
		}
	case ']', '}':
		return Reject(path, "unexpected closing delimiter")
	}
	return nil
}

func requireEOF(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("decode trailing data: %w", err)
	}
	return Reject("$", fmt.Sprintf("trailing JSON value %v", token))
}

func inspectSecurity(data []byte) error {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return fmt.Errorf("inspect document: %w", err)
	}
	return inspectValue(value, "$")
}

func inspectValue(value any, path string) error {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			fieldPath := path + "." + key
			if isInlineShellField(key) {
				return Reject(fieldPath, "inline shell is forbidden")
			}
			if err := inspectValue(child, fieldPath); err != nil {
				return err
			}
		}
	case []any:
		for index, child := range typed {
			if err := inspectValue(child, fmt.Sprintf("%s[%d]", path, index)); err != nil {
				return err
			}
		}
	case string:
		if isSecretLike(typed) {
			return Reject(path, "secret-like value; use a secret reference")
		}
	}
	return nil
}

func isInlineShellField(key string) bool {
	normalized := strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(key))
	switch normalized {
	case "command", "commands", "exec", "execute", "hook", "hooks", "installcommand", "postinstall", "preinstall", "run", "script", "shell":
		return true
	default:
		return false
	}
}
