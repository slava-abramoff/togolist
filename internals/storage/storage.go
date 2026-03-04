package storage

import (
	"os"
	"strings"
)

type Task struct {
	ID          int
	Title       string
	Desc        string
	Priority    string
	IsCompleted bool
	Created     string
	Updated     string
}

func Append(task Task) (Task, error) {
	data, err := os.ReadFile("task.txt")
	if err != nil {
		return Task{}, err
	}

	var strData string

	if len(data) > 0 {
		tasksStr := string(data)
		lines := strings.Split(tasksStr, "\n")

		lastLine := lines[len(lines)-1]
		lastTask := ConvertStrToTask(lastLine)

		task.ID += lastTask.ID + 1

		newLine := ConvertTaskToStr(task)

		lines = append(lines, newLine)
		strData = strings.Join(lines, "\n")
	} else {
		task.ID = 1

		taskStr := ConvertTaskToStr(task)

		strData = taskStr + "\n"
	}

	err = os.WriteFile("tasks.txt", []byte(strData), 0644)
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func GetOne() {}

func GetMany() {}

func Update() {}

func Delete() {}
