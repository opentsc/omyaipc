package schema

import (
	"fmt"
	"os"
	"strings"
)

type Source interface {
	~string | ~[]byte
}

func ReadSource[T Source](source T) ([]byte, error) {
	switch value := any(source).(type) {
	case string:
		trimmed := strings.TrimSpace(value)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			return []byte(value), nil
		}
		data, err := os.ReadFile(value)
		if err != nil {
			return nil, fmt.Errorf("read schema source %q: %w", value, err)
		}
		return data, nil
	case []byte:
		return append([]byte(nil), value...), nil
	default:
		return nil, fmt.Errorf("unsupported schema source %T", source)
	}
}
