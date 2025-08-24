package events

import "errors"

type Priority string // определяем тип Приоритет на базе типа string

const ( // набор констант
	PriorityLow    Priority = "low" //константа PriorityLow с типом Priority и значнием "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

func (p Priority) Validate() error {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return nil
	default:
		return errors.New("invalid priority")
	}
}