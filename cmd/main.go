package main

import (
	"flag"
	"fmt"
	"togoli/internals/storage"
)

func main() {
	add := flag.Bool("ADD", false, "HELP")
	upd := flag.Int("UPD", 0, "HELP")
	list := flag.Bool("LIST", false, "HELP")
	del := flag.Int("DEL", 0, "HELP")
	flag.Parse()

	if add != nil && *add {
		task, err := storage.Save("1 tesk test")
		if err != nil {
			fmt.Println(err.Error())
			return
		}

		fmt.Println(task)
		return
	}

	if upd != nil && *upd > 0 {
		task, err := storage.GetById(*upd)
		if err != nil {
			fmt.Println(err.Error())
			return
		}

		fmt.Println(task)
		return
	}

	if list != nil && *list {
		fmt.Println("Вы запросили таску")
		return
	}

	if del != nil && *del > 0 {
		fmt.Println("Вы удалили таску")
		return
	}
}
