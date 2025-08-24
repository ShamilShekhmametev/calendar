package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/ShamilShekhmametev/app/calendar"
	"github.com/ShamilShekhmametev/app/events"
	"github.com/ShamilShekhmametev/app/logger"
	"github.com/ShamilShekhmametev/app/reminder"
	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
)

type Cmd struct {
	calendar *calendar.Calendar 
	log string
	logger *logger.MyLogger
}

var mu sync.Mutex

func (c *Cmd) writeInLog(text string) {
	mu.Lock()
	defer mu.Unlock()
	c.log += "\n" + text
}

func (c *Cmd) PrintLog() {
	fmt.Print(c.log)
}

func (c *Cmd) Log(msg string, isError bool) {
	fmt.Println(msg)
	c.writeInLog(msg)
	if (isError) {
		c.logger.Error(msg)
	} else {
		c.logger.Info(msg)
	}
	
}

func NewCmd(c *calendar.Calendar, l *logger.MyLogger) *Cmd {
	return &Cmd{
		calendar: c, 
		logger: l,
	}
}

func (c *Cmd) executor(input string) {
	parts, err := shlex.Split(input)
	if err != nil {
		fmt.Println(err)
	} 
	
	cmd := strings.ToLower(parts[0])

	switch cmd { 
	case "add":
		if len(parts) < 4 {
			c.Log("Формат: add \"название события\" \"дата и время\" \"приоритет\"", false)
			return
		}

		title := parts[1]
		date := parts[2]
		priority := events.Priority(parts[3])

		e, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			c.Log("Ошибка добавления:" + err.Error(), true)
		} else {
			c.Log("Событие: " + e.ID + "добавлено", false)
		}

	case "delete":
		if len(parts) < 2 {
			c.Log("Формат: delete \"ключ\"", false)
			return
		}

		key := parts[1]
		c.calendar.DeleteEvent(key)
		c.Log("Событие с ключом " + key + " добавлено", false)

	case "edit":
		if len(parts) < 5 {
			c.Log("Формат: edit \"id\" \"название события\" \"дата и время\" \"приоритет\"", false)
			return
		}

		id := parts[1]
		title := parts[2]
		date := parts[3]
		priority := events.Priority(parts[4])

		err := c.calendar.EditEvent(id, title, date, priority)
		if err != nil {
			c.Log("Ошибка изменения: " + err.Error(), true)
		} else {
			c.Log("Событие: " + title + " изменено", false)
		}
	
	case "list":
		events := c.calendar.GetEvents()
		for _, event := range events {
			c.Log(event.Title + " - " + event.StartAt.Format("Mon Jan 2 15:04:05 MST 2006"), false)
		}
	
	case "log":
		c.PrintLog()
	
	case "reminder":
		if len(parts) < 3 {
			c.Log("Формат: reminder \"id\" \"время\"", false)
			return
		}

		id := parts[1]
		message := "Напоминание! " + c.calendar.CalendarEvents[id].Title
		date := parts[2]
		err := c.calendar.SetEventReminder(id, message, date)
		if errors.Is(err, reminder.ErrEmptyMessage) {
			c.Log("Can't set reminder with empty message", true)
		}
		if errors.Is(err, calendar.ErrDateFormat) {
			c.Log("Can't set reminder with wrong date", true)
		}
		if err != nil {
			c.Log("Ошибка изменения: " + err.Error(), true)
		}

	case "stop_reminder":
		if len(parts) < 2 {
			c.Log("Формат: stop_reminder \"id\"", false)
			return
		}

		id := parts[1]
		err := c.calendar.CancelEventReminder(id)
		if err != nil {
			c.Log("Ошибка изменения: " + err.Error(), true)
		}
	
	case "help":
		c.Log(`
		Доступные команды:
		Добавление - add "название события" "дата и время" "приоритет"
		Изменение - edit "id" "название события" "дата и время" "приоритет"
		Удаление - delete "ключ"
		Вывод - list
		`, false)

	case "exit":
		close(c.calendar.Notification)
		os.Exit(0)

	default:
		c.Log(`
		Неизвестная команда:
		Введите 'help' для списка команд
		`, false)
	}
}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
    suggestions := []prompt.Suggest{
        {Text: "add", Description: "Добавить событие"},
        {Text: "list", Description: "Показать все события"},
        {Text: "remove", Description: "Удалить событие"},
		{Text: "reminder", Description: "Напоминание для события"},
        {Text: "help", Description: "Показать справку"},
        {Text: "exit", Description: "Выйти из программы"},
    }

    return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}


func (c *Cmd) Run() {
	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("> "),
	)
	go func() { 
	  for msg := range c.calendar.Notification {
		c.Log(msg, false)
	  }
	}()
	p.Run()
}