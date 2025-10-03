package main

import "fmt"

type Task struct {
	ID        int
	Title     string
	Completed bool
}

type TaskManager struct {
	tasks  []Task
	nextID int
}

func (tm *TaskManager) AddTask(title string) {
	task := Task{
		ID:    tm.nextID,
		Title: title,
	}
	tm.tasks = append(tm.tasks, task)
	tm.nextID++
}

func (tm *TaskManager) RemoveTask(id int) {
	for i, task := range tm.tasks {
		if task.ID == id {
			tm.tasks = append(tm.tasks[:i], tm.tasks[i+1:]...)
			return
		}
	}
}

func (tm *TaskManager) CompleteTask(id int) {
	for i, task := range tm.tasks {
		if task.ID == id {
			tm.tasks[i].Completed = true
			return
		}
	}
}

func (tm *TaskManager) GetTasks() []Task {
	return tm.tasks
}

func (tm *TaskManager) GetCompletedTasks() []Task {
	var completed []Task
	for _, task := range tm.tasks {
		if task.Completed {
			completed = append(completed, task)
		}
	}
	return completed
}

func (tm *TaskManager) GetActiveTasks() []Task {
	var active []Task
	for _, task := range tm.tasks {
		if !task.Completed {
			active = append(active, task)
		}
	}
	return active
}

func main() {
	manager := TaskManager{}

	manager.AddTask("Купить хлеб")
	manager.AddTask("Сделать уроки")
	manager.AddTask("Позвонить маме")

	manager.CompleteTask(1)
	manager.RemoveTask(2)

	fmt.Println("Все задачи:")
	for _, task := range manager.GetTasks() {
		status := "активно"
		if task.Completed {
			status = "выполнено"
		}
		fmt.Printf("%d. %s [%s]\n", task.ID, task.Title, status)
	}

	fmt.Println("\nАктивные задачи:")
	for _, task := range manager.GetActiveTasks() {
		fmt.Printf("%d. %s\n", task.ID, task.Title)
	}
}
