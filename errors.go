package restErrors

import (
	"fmt"

	"github.com/labstack/echo/v4"
)

type RestError struct {
	Status bool          `json:"status"` //HTTP Status Code
	Error  InternalError `json:"error,omitempty"`
	Data   *interface{}  `json:"data"`
}

type InternalError struct {
	ErrorCode int    `json:"error_code"` //Internal Error Code
	Message   string `json:"message"`
	Type      string `json:"type"`
	Field     string `json:"field,omitempty"`
}

type MissingFieldLocation int

const (
	MissingFieldInBody MissingFieldLocation = iota
	MissingFieldInHeader
	MissingFieldInQuery
)

func MissingField(location MissingFieldLocation, field string, message string) *echo.HTTPError {
	if location == MissingFieldInBody {
		return missingFieldInBody(field, message)
	} else if location == MissingFieldInHeader {
		return missingFieldInHeader(field, message)
	} else {
		return missingFieldInQuery(field, message)
	}
}

func missingFieldInBody(field string, message string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 400,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 4000,
				Field:     field,
				Message:   messageBuilder(message, field, "'%s' field required but not exist in body or empty"),
				Type:      "missingFieldInBody",
			},
		},
	}
}

func missingFieldInHeader(field string, message string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 400,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 4001,
				Field:     field,
				Message:   messageBuilder(message, field, "'%s' field required but not exist in header or empty"),
				Type:      "missingFieldInHeader",
			},
		},
	}
}

func missingFieldInQuery(field string, message string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 400,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 4002,
				Field:     field,
				Message:   messageBuilder(message, field, "'%s' field required but not exist in query or empty"),
				Type:      "missingFieldInQuery",
			},
		},
	}
}

func Throttle(code int, message string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 429,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: code,
				Message:   message,
				Type:      "throttle",
			},
		},
	}
}

func UnacceptableParameter(field string, code int, message string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 422,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: code,
				Message:   message,
				Type:      "unacceptableParameter",
				Field:     field,
			},
		},
	}
}

func UnauthorizedAccess(code int) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 401,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: code,
				Type:      "unauthorizedAccess",
				Message:   "Unauthorized Access",
			},
		},
	}
}

func BadRequest() *echo.HTTPError {
	return &echo.HTTPError{
		Code: 400,
		Message: &RestError{
			Error: InternalError{
				Type: "badRequest",
			},
		},
	}
}

func NotFound(fieldOrRecord string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 404,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 4007,
				Field:     fieldOrRecord,
				Message:   messageBuilder("", fieldOrRecord, "'%s' not found"),
				Type:      "notFound",
			},
		},
	}
}

func SysError(message string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 500,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 1,
				Type:      "sysError",
				Message:   message,
			},
		},
	}
}

func DatabaseError() *echo.HTTPError {
	return &echo.HTTPError{
		Code: 500,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 2,
				Type:      "databaseError",
			},
		},
	}
}

func RefuseToRespond(reason string) *echo.HTTPError {
	return &echo.HTTPError{
		Code: 426,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 426,
				Type:      "refusesToRespond unauthorized request",
				Message:   reason,
			},
		},
	}
}

func CacheError() *echo.HTTPError {
	return &echo.HTTPError{
		Code: 500,
		Message: &RestError{
			Error: InternalError{
				ErrorCode: 3,
				Type:      "cacheError",
			},
		},
	}
}

// TOOLS
func messageBuilder(message string, field, template string) string {
	if message == "" {
		return fmt.Sprintf(template, field)
	} else {
		return message
	}
}
