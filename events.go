package main

import (
 "strings"
 "time"

 "github.com/gofiber/fiber/v2"
)

func GetEvents(c *fiber.Ctx) error {
 events := store.GetAllEvents()
 return c.JSON(events)
}

func SearchEvents(c *fiber.Ctx) error {
 keyword := c.Query("q")
 if keyword == "" {
  return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "требуется параметр q"})
 }
 results := store.SearchEvents(keyword)
 return c.JSON(results)
}

func GetEventByID(c *fiber.Ctx) error {
 id := c.Params("id")
 event, ok := store.GetEvent(id)
 if !ok {
  return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "мероприятие не найдено"})
 }
 return c.JSON(event)
}

func CreateEvent(c *fiber.Ctx) error {
 event := new(Event)
 if err := c.BodyParser(event); err != nil {
  return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ошибка парсинга JSON"})
 }
 if err := store.AddEvent(*event); err != nil {
  return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
 }
 return c.
Status(fiber.StatusCreated).JSON(event)
}

func UpdateEvent(c *fiber.Ctx) error {
 id := c.Params("id")
 _, ok := store.GetEvent(id)
 if !ok {
  return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "мероприятие не найдено"})
 }
 updated := new(Event)
 if err := c.BodyParser(updated); err != nil {
  return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ошибка парсинга JSON"})
 }
 updated.ID = id // сохраняем ID
 if err := store.UpdateEvent(id, *updated); err != nil {
  return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
 }
 return c.JSON(updated)
}

func DeleteEvent(c *fiber.Ctx) error {
 id := c.Params("id")
 if err := store.DeleteEvent(id); err != nil {
  return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
 }
 return c.SendStatus(fiber.StatusNoContent)
}

func RegisterForEvent(c *fiber.Ctx) error {
 username, ok := c.Locals("currentUser").(string)
 if !ok {
  return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "требуется аутентификация"})
 }
 role, _ := c.Locals("currentRole").(UserRole)
 if role != RoleStudent {
  return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "только студенты могут записываться"})
 }

 id := c.Params("id")
 if err := store.RegisterParticipant(id); err != nil {
  return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
 }
 return c.JSON(fiber.Map{"message": "вы успешно записаны"})
}

func GetStatistics(c *fiber.Ctx) error {
 events := store.GetAllEvents()
 total := 0
 for _, e := range events {
  total += e.Participants
 }
 return c.JSON(fiber.Map{
  "total_participants": total,
  "events":             events,
 })
}