package storage

import (
	"fmt"
	"strconv"
	"strings"
)

func ConvertTaskToStr(t Task) string {
	return fmt.Sprint(
		t.ID,
		" "+t.Title,
		" "+t.Desc,
		" "+t.Priority+" ",
		t.IsCompleted,
		" "+t.Created,
		" "+t.Updated,
	)
}

func ConvertStrToTask(s string) Task {
	arr := strings.Split(s, " ")

	id, err := strconv.Atoi(arr[0])
	if err != nil {
		return Task{}
	}

	completed, err := strconv.ParseBool(arr[4])
	if err != nil {
		completed = false
	}

	return Task{
		ID:          id,
		Title:       arr[1],
		Desc:        arr[2],
		Priority:    arr[3],
		IsCompleted: completed,
		Created:     arr[5],
		Updated:     arr[6],
	}
}
