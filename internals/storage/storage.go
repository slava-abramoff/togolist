package storage

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Save(file *os.File, task string) (string, error) {
	_, err := file.WriteString(task + "\n")
	if err != nil {
		return "", fmt.Errorf("Ошибка записи задачи: %s", err.Error())
	}
	return task, nil
}

func GetById(file *os.File, id int) (string, error) {
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		task := scanner.Text()
		t := strings.Split(task, " ")

		taskId, err := strconv.Atoi(t[0])
		if err != nil {
			return "", fmt.Errorf("Ошибка при чтении файла: %s", err.Error())
		}

		if taskId == id {
			return task, nil
		}
	}

	return "", errors.New("Задача с таким ID не найдена")
}

func DeleteById(temp, file *os.File, id int) (string, error) {
	return "", nil
}

func ReadFrom(file *os.File, from string) (string, error) {
	if from == "start" {
		// TODO первая запись с начала
		return "", nil
	} else {
		// TODO первая запись с конца
		return "", nil
	}
}

func openFile(flag int) (*os.File, error) {
	return os.OpenFile("task.txt", flag, 0644)
}
