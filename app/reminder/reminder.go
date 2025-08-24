package reminder

import (
	"errors"
	"fmt"
	"time"
)

type Reminder struct {
	Message string
	At      time.Duration
	Sent    bool
	Timer   *time.Timer
	Notify  func(string)
}

var ErrEmptyMessage = errors.New("message is empty")

func NewReminder(message string, at time.Duration, notify func(string)) (*Reminder, error) {
	if message == "" {
		return nil, fmt.Errorf("can't create reminder: %w", ErrEmptyMessage)
	}
	return &Reminder{
		Message: message,
		At:      at,
		Sent:    false,
		Timer:	 nil,
		Notify:  notify,
	}, nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}
	r.Notify(r.Message)
	r.Sent = true
}

func (r *Reminder) Start() {
	r.Timer = time.AfterFunc(r.At, r.Send)
}

func (r *Reminder) Stop() {
	r.Timer.Stop()
}