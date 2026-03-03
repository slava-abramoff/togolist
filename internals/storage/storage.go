package storage

import (
	"fmt"
	"os"
)

func Save(task string) (string, error) {
	file, err := openFile(os.O_CREATE, 0777)
	if err != nil {
		return "", fmt.Errorf("Ошибка при открытии файла: %f", err)
	}
	defer file.Close()

	_, err = file.WriteString(task + "\n")
	if err != nil {
		return "", fmt.Errorf("Ошибка записи задачи: %d", err)
	}
	return task, nil
}

func openFile(flag int, perm os.FileMode) (*os.File, error) {
	return os.OpenFile("task.txt", flag, perm)
}
