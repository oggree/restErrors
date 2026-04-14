# restErrors

A standardized error generator for the [Echo](https://echo.labstack.com/) web framework. It provides structured JSON error responses that follow a consistent schema.

## Installation

```bash
go get -u github.com/oggree/restErrors
```

## Usage

Integrate `restErrors` seamlessly with your Echo route handlers:

```go
package main

import (
	"github.com/labstack/echo/v4"
	"github.com/oggree/restErrors"
)

func GetUserHandler(c echo.Context) error {
	id := c.QueryParam("id")
	if id == "" {
        // Returns a 400 Bad Request with a structured error payload
		return restErrors.MissingField(restErrors.MissingFieldInQuery, "id", "")
	}

	// Example: returning a standardized Not Found error status
	return restErrors.NotFound("user")
}

func main() {
	e := echo.New()
	e.GET("/user", GetUserHandler)
	e.Logger.Fatal(e.Start(":8080"))
}
```

## Standard Error Structure

A typical error response from this library will look like:

```json
{
  "status": false,
  "error": {
    "error_code": 4002,
    "message": "'id' field required but not exist in query or empty",
    "type": "missingFieldInQuery",
    "field": "id"
  },
  "data": null
}
```
