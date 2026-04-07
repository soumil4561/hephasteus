package utils

import (
	"encoding/json"
	"log/slog"

	"github.com/labstack/echo/v5"
)

func GetJSONRawBody(c *echo.Context, logger *slog.Logger) map[string]interface{} {
	jsonBody := make(map[string]interface{})
	err := json.NewDecoder(c.Request().Body).Decode(&jsonBody)
	if err != nil {
		logger.Error("empty json body")
		return nil
	}
	return jsonBody
}

func GetUserIdFromEchoContext(c *echo.Context, logger *slog.Logger) (int, error) {
	userID, ok := c.Get("userID").(int)
	if !ok {
		logger.Error("error getting user id from context post jwt claim resolution")
		return userID, &AppError{}
	}
	return userID, nil
}
