package main

import (
 "github.com/gofiber/fiber/v2"
)

func RequireAuth(allowedRoles ...UserRole) fiber.Handler {
 return func(c *fiber.Ctx) error {
  username := c.Get("X-Username")
  if username == "" {
   return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "требуется аутентификация"})
  }
  user, ok := store.Users[username]
  if !ok {
   return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "пользователь не найден"})
  }
  for _, role := range allowedRoles {
   if user.Role == role {
    c.Locals("currentUser", user.Username)
    c.Locals("currentRole", user.Role)
    return c.Next()
   }
  }
  return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "недостаточно прав"})
 }
}