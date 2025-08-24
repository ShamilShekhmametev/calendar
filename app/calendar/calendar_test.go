package calendar

import (
	"testing"

	"github.com/ShamilShekhmametev/app/storage"
)

func TestAddEvent(t *testing.T) {
	s := storage.NewJsonStorage("calendar.json")
	c := NewCalendar(s)
	event, _ :=c.AddEvent("тест", "2024/04/04", "low")
	if (event.Title != "тест") {
		t.Errorf("Expected тест, got %s", event.Title)
	}
}

func TestGetEvents(t *testing.T) {
	s := storage.NewJsonStorage("calendar.json")
	c := NewCalendar(s)
	c.AddEvent("тест", "2024/04/04", "low")
	events := c.GetEvents()
	if (len(events) != 1) {
		t.Errorf("Expected 1, got %d", len(events))
	}
}