package main

var allPageData PageData

var HeaderData = Header{
	Title: "ToDo List",
	Text:  "Make your task list!",
}

var TaskListData TaskList

func init() {
	allPageData.Header = HeaderData
	allPageData.TaskList.Tasks = []Task{
		{Id: 1, Text: "Make task list", Status: false},
		{Id: 2, Text: "Make it without looking", Status: false},
		{Id: 14, Text: "Make it without looking", Status: false},
	}

	allPageData.TaskList.LastId = getMaxId(allPageData.TaskList.Tasks)
}
func getMaxId(T []Task) int {
	maxId := 0
	for _, t := range T {
		if t.Id > maxId {
			maxId = t.Id
		}
	}
	return maxId
}
