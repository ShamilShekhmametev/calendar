package events

import (
	"errors"
	"regexp"
	"time"

	"github.com/ShamilShekhmametev/app/reminder"
	"github.com/araddon/dateparse"
	"github.com/google/uuid"
)

type Event struct {
    ID string         `json:"id"`
    Title   string    `json:"title"`
    StartAt time.Time `json:"-"`
    Priority Priority `json:"priority"`
    Reminder *reminder.Reminder `json:"-"`
}

func getNextID() string {
    return uuid.New().String() // создает и возвращает уникальный айди
}

func IsValidTitle(title string) bool {
    pattern := "^[а-яА-Я0-9 ]{3,50}$"
    matched, err := regexp.MatchString(pattern, title) // проверка
    if err != nil {
        return false
    }
    return matched
}

func NewEvent(title string, dateStr string, priority Priority) (Event, error) {
    isValid := IsValidTitle(title)
    if !isValid {
        return Event{}, errors.New("неверный формат заголовка")
    }
    err := Priority.Validate(priority)
    if err != nil {
        return Event{}, err
    }
    t, err := dateparse.ParseAny(dateStr)
    if err != nil {
			return Event{}, errors.New("неверный формат даты")
    }
    return Event{
        ID: getNextID(),
        Title:   title,
        StartAt: t,
        Priority: priority,
        Reminder: nil,
    }, nil
}

func (e *Event) Update(title string, date string, priority Priority) (error) {
    isValid := IsValidTitle(title)
        if !isValid {
        return errors.New("неверный формат заголовка")
    }
    err := Priority.Validate(priority)
    if err != nil {
        return err
    }
    t, err := dateparse.ParseAny(date)
    if err != nil {
			return errors.New("неверный формат даты")
    }
    e.Title = title
    e.StartAt = t
    e.Priority = priority
    return nil
}

func (e *Event) AddReminder(message string, at time.Duration, callback func(string)) error {
	var err error = nil
	e.Reminder, err = reminder.NewReminder(message, at, callback)
    if (err != nil) {
        return err
    }
    e.Reminder.Start()
    return nil
} 

func (e *Event) RemoveReminder() {
    e.Reminder = nil
}