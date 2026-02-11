package main

import "slices"

func (tl *TaskList) DeleteById(id int) {
	tl.Tasks = slices.DeleteFunc(tl.Tasks, func(t Task) bool {
		return t.Id == id
	})
}

func (tl *TaskList) ToggleStatus(id int) {
	for i, task := range tl.Tasks {
		if task.Id == id {
			tl.Tasks[i].Status = !tl.Tasks[i].Status
			return
		}
	}
}
func (tl *TaskList) AddTask(t string) {
	tl.LastId++
	var newTask Task
	newTask.Id = tl.LastId
	newTask.Status = false
	newTask.Text = t
	tl.Tasks = append(tl.Tasks, newTask)
}
