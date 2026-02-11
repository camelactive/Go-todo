package main

type PageData struct {
	Header   Header
	TaskList TaskList
}

type Header struct {
	Title string
	Text  string
}

type Task struct {
	Id     int
	Text   string
	Status bool
}

type TaskList struct {
	Tasks  []Task
	LastId int
}
