package utils

import "github.com/labstack/echo/v5"

type AppError struct {
	HTTPStatus int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Internal   error  `json:"-"`
}

// Implement the error interface
func (e *AppError) Error() string {
	return e.Message
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Envelope struct {
	Success  bool      `json:"success"`
	Message  string    `json:"message,omitempty"`
	Data     any       `json:"data,omitempty"`
	Error    *APIError `json:"error,omitempty"`
	Metadata *Metadata `json:"metadata,omitempty"`
}

type Metadata struct {
	CurrentPage int `json:"current_page,omitempty"`
	PageSize    int `json:"page_size,omitempty"`
	TotalItems  int `json:"total_items,omitempty"`
}

func JSONResponse(c *echo.Context, statusCode int, message string, data any, meta *Metadata) error {
	c.Response().Header().Add("Content-Type", "application/json")
	return c.JSON(statusCode, &Envelope{
		Success:  statusCode >= 200 && statusCode < 300,
		Message:  message,
		Data:     data,
		Metadata: meta,
	})
}

func ErrorResponse(c *echo.Context, statusCode int, errorCode string, message string) error {
	c.Response().Header().Add("Content-Type", "application/json")
	return c.JSON(statusCode, Envelope{
		Success: false,
		Error: &APIError{
			Code:    errorCode,
			Message: message,
		},
	})
}

func NoContentResponse(c *echo.Context, statusCode int) error {
	return c.NoContent(statusCode)
}
