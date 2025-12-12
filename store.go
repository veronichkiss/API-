package main

import (
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "sort"
 "strings"
 "time"

 "github.com/google/uuid"
 "golang.org/x/crypto/bcrypt"
)

const (
 eventsFilePath = "events.json"
 usersFilePath  = "users.json"
)

type CatalogStore struct {
 Events map[string]Event
 Users  map[string]User
}

func NewCatalogStore() *CatalogStore {
 store := &CatalogStore{
  Events: make(map[string]Event),
  Users:  make(map[string]User),
 }
 _ = store.LoadEvents()
 _ = store.LoadUsers()
 return store
}

// --- Events ---
func (cs *CatalogStore) LoadEvents() error {
 data, err := os.ReadFile(eventsFilePath)
 if err != nil {
  if os.IsNotExist(err) {
   return nil
  }
  return fmt.Errorf("ошибка чтения events.json: %w", err)
 }
 var list []Event
 if err := json.Unmarshal(data, &list); err != nil {
  return fmt.Errorf("ошибка парсинга events.json: %w", err)
 }
 for _, e := range list {
  cs.Events[e.ID] = e
 }
 return nil
}

func (cs *CatalogStore) SaveEvents() error {
 list := make([]Event, 0, len(cs.Events))
 for _, e := range cs.Events {
  list = append(list, e)
 }
 data, _ := json.MarshalIndent(list, "", "  ")
 return os.WriteFile(eventsFilePath, data, 0644)
}

// --- Users ---
func (cs *CatalogStore) LoadUsers() error {
 data, err := os.ReadFile(usersFilePath)
 if err != nil {
  if os.IsNotExist(err) {
   return nil
  }
  return fmt.Errorf("ошибка чтения users.json: %w", err)
 }
 var list []User
 if err := json.Unmarshal(data, &list); err != nil {
  return fmt.Errorf("ошибка парсинга users.json: %w", err)
 }
 for _, u := range list {
  cs.Users[u.Username] = u
 }
 return nil
}

func (cs *CatalogStore) SaveUsers() error {
 list := make([]User, 0, len(cs.Users))
 for _, u := range cs.Users {
  list = append(list, u)
 }
 data, _ := json.MarshalIndent(list, "", "  ")
 return os.WriteFile(usersFilePath, data, 0644)
}

// --- Auth ---
func (cs *CatalogStore) RegisterUser(username, password string, role UserRole) error {
 if _, exists := cs.Users[username]; exists {
  return errors.New("пользователь уже существует")
 }
 if len(password) < 6 {
  return errors.New("пароль должен быть не менее 6 символов")
 }
 hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
 cs.Users[username] = User{Username: username, Password: string(hash), Role: role}
 return cs.SaveUsers()
}

func (cs *CatalogStore) AuthenticateUser(username, password string) (UserRole, error) {
 user, ok := cs.Users[username]
 if !ok {
  return "", errors.New("пользователь не найден")
 }
 if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
  return "", errors.New("неверный пароль")
 }
 return user.Role, nil
}

// --- Events CRUD ---
func (cs *CatalogStore) AddEvent(e Event) error {
 e.ID = uuid.NewString()
 cs.Events[e.ID] = e
 return cs.SaveEvents()
}

func (cs *CatalogStore) GetEvent(id string) (Event, bool) {
 e, ok := cs.Events[id]
 return e, ok
}

func (cs *CatalogStore) UpdateEvent(id string, e Event) error {
 if _, ok := cs.Events[id]; !ok {
  return errors.New("мероприятие не найдено")
 }
 e.ID = id
 cs.
Events[id] = e
 return cs.SaveEvents()
}

func (cs *CatalogStore) DeleteEvent(id string) error {
 if _, ok := cs.Events[id]; !ok {
  return errors.New("мероприятие не найдено")
 }
 delete(cs.Events, id)
 return cs.SaveEvents()
}

func (cs *CatalogStore) GetAllEvents() []Event {
 list := make([]Event, 0, len(cs.Events))
 for _, e := range cs.Events {
  list = append(list, e)
 }
 sort.Slice(list, func(i, j int) bool {
  return list[i].Date.Before(list[j].Date)
 })
 return list
}

func (cs *CatalogStore) SearchEvents(keyword string) []Event {
 var res []Event
 kw := strings.ToLower(keyword)
 for _, e := range cs.Events {
  if strings.Contains(strings.ToLower(e.Title), kw) ||
   strings.Contains(e.Date.Format("02.01.2006"), kw) {
   res = append(res, e)
  }
 }
 return res
}

func (cs *CatalogStore) RegisterParticipant(id string) error {
 e, ok := cs.Events[id]
 if !ok {
  return errors.New("мероприятие не найдено")
 }
 e.Participants++
 cs.Events[id] = e
 return cs.SaveEvents()
}