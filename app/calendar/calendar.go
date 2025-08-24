package calendar

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ShamilShekhmametev/app/events"
	"github.com/ShamilShekhmametev/app/reminder"
	"github.com/ShamilShekhmametev/app/storage"
)

type Calendar struct {
	CalendarEvents map[string]*events.Event `json:"events"`
	Storage storage.Store `json:"-"`
	Notification chan string `json:"-"`
}

func NewCalendar(s storage.Store) *Calendar {
	return &Calendar{
		CalendarEvents: make(map[string]*events.Event),
		Storage: s,
		Notification: make(chan string),
	}
}

func (c *Calendar) AddEvent(title string, date string, priority events.Priority) (events.Event, error) {
	defer func () {
		err := c.Save()
		if err != nil {
			fmt.Println("Error:", err)
		}
	}()
    e, err := events.NewEvent(title, date, priority) 
	if err != nil {
		return events.Event{}, err
	}
	c.CalendarEvents[e.ID] = &e
	fmt.Println("Событие добавлено:", e.Title)
	return e, nil
}

func (c *Calendar) DeleteEvent(key string) {
	defer func () {
		err := c.Save()
		if err != nil {
			fmt.Println("Error:", err)
		}
	}()
	if key == "" {
		fmt.Println("Пустое поле")
	}
	delete(c.CalendarEvents, key)
}

func (c *Calendar) EditEvent(id string, title string, dateStr string, priority events.Priority) (error) {
	defer func () {
		err := c.Save()
		if err != nil {
			fmt.Println("Error:", err)
		}
	}()
	e, exists := c.CalendarEvents[id]
	if !exists {
		return errors.New("event with key " + id + " not found")
	}
	err := e.Update(title, dateStr, priority)
	if err != nil {
		return err
	}
	c.CalendarEvents[id] = e
	return nil
}

func (c *Calendar) GetEvents() map[string]*events.Event {
	return c.CalendarEvents
}

var ErrDateFormat = errors.New("неверный формат даты")

func (c *Calendar) SetEventReminder(id string, message string, date string) error {
	if message == "" {
		return reminder.ErrEmptyMessage
	}
	e, exists := c.CalendarEvents[id]
	if !exists {
		return errors.New("event with key " + id + " not found")
	}
	at, err := time.ParseDuration(date)
    if err != nil {
		return fmt.Errorf("can't set reminder in event: %w", ErrDateFormat)
    }
	err = e.AddReminder(message, at, c.Notify)
	if (err != nil) {
		return err
	}
	return nil
}

// func (c *Calendar) RemoveEventReminder(id string) error {
// 	e, exists := c.CalendarEvents[id]
// 	if !exists {
// 		return errors.New("event with key " + id + " not found")
// 	}
// 	e.RemoveReminder()
// 	return nil
// }

func (c *Calendar) CancelEventReminder(id string) error {
	e, exists := c.CalendarEvents[id]
	if !exists {
		return errors.New("event with key " + id + " not found")
	}
	e.Reminder.Stop()
	e.RemoveReminder()
	return nil
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
 	err = c.Storage.Save(data)
	return err
}

func (c *Calendar) Load() error {
	data, err := c.Storage.Load() 
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &c)
	return err
}

func (c *Calendar) Notify(msg string) {
	c.Notification <- msg
}