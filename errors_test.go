package restErrors

import (
	"testing"
)

func TestMissingField(t *testing.T) {
	tests := []struct {
		name         string
		location     MissingFieldLocation
		field        string
		message      string
		expectedCode int
		expectedType string
	}{
		{"Body default message", MissingFieldInBody, "email", "", 4000, "missingFieldInBody"},
		{"Header custom message", MissingFieldInHeader, "Authorization", "Auth required", 4001, "missingFieldInHeader"},
		{"Query default message", MissingFieldInQuery, "id", "", 4002, "missingFieldInQuery"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := MissingField(tt.location, tt.field, tt.message)
			if err.Code != 400 {
				t.Errorf("Expected HTTP 400, got %d", err.Code)
			}
			restErr, ok := err.Message.(*RestError)
			if !ok {
				t.Fatalf("Expected message to be *RestError, got %T", err.Message)
			}
			if restErr.Error.ErrorCode != tt.expectedCode {
				t.Errorf("Expected ErrorCode %d, got %d", tt.expectedCode, restErr.Error.ErrorCode)
			}
			if restErr.Error.Type != tt.expectedType {
				t.Errorf("Expected Type %s, got %s", tt.expectedType, restErr.Error.Type)
			}
			if restErr.Error.Field != tt.field {
				t.Errorf("Expected Field %s, got %s", tt.field, restErr.Error.Field)
			}
		})
	}
}

func TestThrottle(t *testing.T) {
	err := Throttle(4290, "Slow down")
	if err.Code != 429 {
		t.Errorf("Expected HTTP 429, got %d", err.Code)
	}
	restErr := err.Message.(*RestError)
	if restErr.Error.ErrorCode != 4290 || restErr.Error.Message != "Slow down" {
		t.Errorf("Unexpected RestError details: %+v", restErr.Error)
	}
}

func TestUnacceptableParameter(t *testing.T) {
	err := UnacceptableParameter("status", 4220, "Invalid status")
	if err.Code != 422 {
		t.Errorf("Expected HTTP 422, got %d", err.Code)
	}
	restErr := err.Message.(*RestError)
	if restErr.Error.Field != "status" || restErr.Error.ErrorCode != 4220 {
		t.Errorf("Unexpected RestError details: %+v", restErr.Error)
	}
}

func TestBasicErrors(t *testing.T) {
	tests := []struct {
		name         string
		errFunc      func() *RestError
		expectedHttp int
		expectedCode int
		expectedType string
	}{
		{
			"UnauthorizedAccess",
			func() *RestError { return UnauthorizedAccess(4010).Message.(*RestError) },
			401, 4010, "unauthorizedAccess",
		},
		{
			"BadRequest",
			func() *RestError { return BadRequest().Message.(*RestError) },
			400, 0, "badRequest", // BadRequest does not set an explicit code, defaults to 0
		},
		{
			"NotFound",
			func() *RestError { return NotFound("user").Message.(*RestError) },
			404, 4007, "notFound",
		},
		{
			"SysError",
			func() *RestError { return SysError("kernel panic").Message.(*RestError) },
			500, 1, "sysError",
		},
		{
			"DatabaseError",
			func() *RestError { return DatabaseError().Message.(*RestError) },
			500, 2, "databaseError",
		},
		{
			"CacheError",
			func() *RestError { return CacheError().Message.(*RestError) },
			500, 3, "cacheError",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We recreate the HTTP error to check the HTTP code by invoking the actual function again
			// since errFunc just gives the RestError part.
			var httpCode int
			switch tt.name {
			case "UnauthorizedAccess":
				httpCode = UnauthorizedAccess(4010).Code
			case "BadRequest":
				httpCode = BadRequest().Code
			case "NotFound":
				httpCode = NotFound("user").Code
			case "SysError":
				httpCode = SysError("kernel").Code
			case "DatabaseError":
				httpCode = DatabaseError().Code
			case "CacheError":
				httpCode = CacheError().Code
			}

			if httpCode != tt.expectedHttp {
				t.Errorf("Expected HTTP %d, got %d", tt.expectedHttp, httpCode)
			}

			restErr := tt.errFunc()
			if restErr.Error.ErrorCode != tt.expectedCode {
				t.Errorf("Expected ErrorCode %d, got %d", tt.expectedCode, restErr.Error.ErrorCode)
			}
			if restErr.Error.Type != tt.expectedType {
				t.Errorf("Expected Type %s, got %s", tt.expectedType, restErr.Error.Type)
			}
		})
	}
}

func TestRefuseToRespond(t *testing.T) {
	err := RefuseToRespond("Invalid token")
	if err.Code != 426 {
		t.Errorf("Expected HTTP 426, got %d", err.Code)
	}
	restErr := err.Message.(*RestError)
	if restErr.Error.ErrorCode != 426 || restErr.Error.Message != "Invalid token" {
		t.Errorf("Unexpected RestError details: %+v", restErr.Error)
	}
}

func TestMessageBuilder(t *testing.T) {
	customMsg := messageBuilder("Custom Error", "field", "'%s' is bad")
	if customMsg != "Custom Error" {
		t.Errorf("Expected 'Custom Error', got '%s'", customMsg)
	}

	defaultMsg := messageBuilder("", "email", "'%s' is missing")
	if defaultMsg != "'email' is missing" {
		t.Errorf("Expected ''email' is missing', got '%s'", defaultMsg)
	}
}
