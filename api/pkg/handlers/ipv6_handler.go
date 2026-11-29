package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"

	"github.com/NdoleStudio/httpmock/pkg/models"
	"github.com/NdoleStudio/httpmock/pkg/validators"
	"github.com/gofiber/fiber/v2"
)

func RegisterIPv6Route(app *fiber.App, host string, verify func(context.Context, string) (bool, error), probe func(context.Context, models.IPv6Request) models.IPv6Result) {
	slots := make(chan struct{}, 100)
	app.All("/ipv6", func(c *fiber.Ctx) error {
		authority := string(c.Context().Host())
		if hostname, _, err := net.SplitHostPort(authority); err == nil {
			authority = hostname
		}
		if !strings.EqualFold(authority, host) {
			return c.Next()
		}
		c.Set("Cache-Control", "no-store")
		c.Vary("Origin")
		msg := func(code int, message string) error { return c.Status(code).JSON(fiber.Map{"message": message}) }
		if origin := c.Get("Origin"); origin != "" {
			if origin != "https://ipv6.httpmock.dev" {
				return msg(403, "Origin not permitted.")
			}
			c.Set("Access-Control-Allow-Origin", origin)
		}
		switch c.Method() {
		case "OPTIONS":
			c.Set("Access-Control-Allow-Methods", "POST")
			c.Set("Access-Control-Allow-Headers", "Content-Type")
			return c.SendStatus(204)
		case "POST":
		default:
			c.Set("Allow", "POST, OPTIONS")
			return msg(405, "Use POST.")
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			c.Set("Retry-After", "1")
			return msg(503, "All request slots are busy. Please retry.")
		}
		if len(c.BodyRaw()) > 1<<20 {
			return msg(413, "Request exceeds 1 MiB.")
		}
		if !c.Is("json") || c.Get("Content-Encoding") != "" {
			return msg(415, "Send uncompressed JSON.")
		}
		var input models.IPv6Request
		if err := json.Unmarshal(c.BodyRaw(), &input); err != nil {
			if errors.Is(err, models.ErrTooManyHeaders) {
				return c.Status(422).JSON(fiber.Map{"errors": []models.FieldError{{Field: "headers", Message: "Use at most 32 headers."}}})
			}
			return msg(400, "Invalid request JSON.")
		}
		input, issues := validators.ValidateIPv6Request(input)
		if len(issues) > 0 {
			return c.Status(422).JSON(fiber.Map{"errors": issues})
		}
		valid, err := verify(c.UserContext(), input.Token)
		if err != nil {
			return msg(503, "Verification service unavailable. Please retry.")
		}
		if !valid {
			return msg(403, "Verification failed. Please retry.")
		}
		input.Token = ""
		return c.JSON(probe(c.UserContext(), input))
	})
}
