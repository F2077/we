package errs

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const (
	ExitOK      = 0
	ExitBlocked = 1
	ExitUsage   = 2
	ExitNoTask  = 3
	ExitSchema  = 4
)

type ExitError struct {
	Message string
	Code    int
	Remedy  string
	Name    string
}

func (e *ExitError) Error() string { return e.Message }

func New(name string, code int, remedy, format string, args ...any) *ExitError {
	return &ExitError{Message: fmt.Sprintf(format, args...), Code: code, Remedy: remedy, Name: name}
}

func Blocked(message, remedy string) *ExitError {
	return &ExitError{Message: message, Code: ExitBlocked, Remedy: remedy, Name: "WeError"}
}

func Usage(remedy, message string) *ExitError {
	return &ExitError{Message: message, Code: ExitUsage, Remedy: remedy, Name: "WeError"}
}

func NoTask() *ExitError {
	return &ExitError{
		Message: "no task state fits this checkout",
		Code:    ExitNoTask,
		Remedy:  "the user starts a task with /we:do",
		Name:    "NoTask",
	}
}

func BadSchema(schema any) *ExitError {
	return &ExitError{
		Message: fmt.Sprintf("task state carries unknown schema %s", schemaRepr(schema)),
		Code:    ExitSchema,
		Remedy:  "remove .we/task.json and run /we:do again; we does not migrate state",
		Name:    "BadSchema",
	}
}

func schemaRepr(v any) string {
	switch t := v.(type) {
	case nil:
		return "None"
	case bool:
		if t {
			return "True"
		}
		return "False"
	case string:
		return "'" + strings.ReplaceAll(t, "'", "\\'") + "'"
	case json.Number:
		return t.String()
	case float64:
		return strconv.FormatFloat(t, 'g', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}
