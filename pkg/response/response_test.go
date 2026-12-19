package response_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

func TestResponseJSONOutputs(t *testing.T) {
	app := fiber.New()

	app.Get("/fail", func(c fiber.Ctx) error {
		return response.Fail(c, fiber.StatusNotFound, "USER_NOT_FOUND", "user with id 123 was not found")
	})

	app.Post("/validation-error", func(c fiber.Ctx) error {
		type Req struct {
			Email    string `json:"email" validate:"required,email"`
			Password string `json:"password" validate:"required,strongpassword"`
		}
		var req Req
		_ = c.Bind().Body(&req)
		if ok, err := response.ValidateOrFail(c, req); !ok {
			return err
		}
		return response.Success(c, fiber.StatusOK, "ok", nil)
	})

	t.Run("fail output", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/fail", nil)
		resp, err := app.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)

		var body response.Envelope
		assert.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.False(t, body.Success)
		assert.NotNil(t, body.Error)
		assert.Equal(t, "USER_NOT_FOUND", body.Error.Code)
	})

	t.Run("validation output", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/validation-error", bytes.NewReader([]byte(`{}`)))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)

		var body response.Envelope
		assert.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.False(t, body.Success)
		assert.NotNil(t, body.Error)
		assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
	})
}
