package main

import (
 "log"

 "github.com/gofiber/fiber/v2"
 "github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
 app := fiber.New()

 app.Use(cors.New())

 // Auth
 app.Post("/auth/register", Register)
 app.Post("/auth/login", Login)

 // Events — общие
 app.Get("/events", GetEvents)
 app.Get("/events/search", SearchEvents)
 app.Get("/events/:id", GetEventByID)

 // Только для студентов
 app.Post("/events/:id/register", RequireAuth(RoleStudent), RegisterForEvent)

 // Только для преподавателей
 app.Post("/events", RequireAuth(RoleInstructor), CreateEvent)
 app.Put("/events/:id", RequireAuth(RoleInstructor), UpdateEvent)
 app.Delete("/events/:id", RequireAuth(RoleInstructor), DeleteEvent)
 app.Get("/stats", RequireAuth(RoleInstructor), GetStatistics)

 log.Println("🚀 Сервер запущен на http://localhost:3000")
 log.Fatal(app.Listen(":3000"))
}


POST /auth/register
{
  "username": "ivan",
  "password": "123456",
  "role": "Студент"
}  Регистрация студента 

POST /auth/login
{
  "username": "ivan",
  "password": "123456"
}  Вход