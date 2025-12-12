package main

import (
 "time"
)

type UserRole string

const (
 RoleStudent    UserRole = "Студент"
 RoleInstructor UserRole = "Преподаватель"
)

type Event struct {
 ID          string    json:"id"
 Title       string    json:"title"
 Date        time.Time json:"date"
 Location    string    json:"location"
 DressCode   string    json:"dress_code"
 Importance  string    json:"importance"
 Category    string    json:"category"
 Participants int      json:"participants"
}

type User struct {
 Username string    json:"username"
 Password string    json:"password" // хэш
 Role     UserRole  json:"role"
}
