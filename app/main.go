package main

import (
	"fmt"

	"github.com/ShamilShekhmametev/app/calendar"
	"github.com/ShamilShekhmametev/app/cmd"
	"github.com/ShamilShekhmametev/app/logger"
	"github.com/ShamilShekhmametev/app/storage"
)

func Add(a int, b int) int {
    return a + b
}

func main() {
	s := storage.NewJsonStorage("calendar.json")
	c := calendar.NewCalendar(s)
	l := logger.NewLogger()
	err := l.Init()
	if (err != nil) {
		fmt.Printf("%s", err.Error())
	}
	cli := cmd.NewCmd(c, l)
	cli.Run()
}