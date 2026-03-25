package models

type Alert struct {
	Type         string
	DeadlineDate Date
	DeadlineTime Time
	Message      string
}
