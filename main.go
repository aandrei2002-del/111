package main

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Task struct {
	Priority string
	Status   string
}

func main() {
	List := map[string]Task{}
	Load(&List, "file")
	scaner := bufio.NewScanner(os.Stdin)
	err := errors.New("не правильный ввод")
	for {
		fmt.Print("> ")
		if ok := scaner.Scan(); !ok {
			PrintErorr(err)
			return
		}
		text := scaner.Text()
		filds := strings.Fields(text)
		if len(filds) == 0 {
			PrintErorr(err)
			continue
		}
		cmd := filds[0]
		switch cmd {
		case "add":
			if len(filds) < 4 {
				PrintErorr(err)
				continue
			}
			err = addTask(&List, filds[1], filds[2], filds[3])
			PrintErorr(err)

		case "remove":
			err = removeTask(&List, filds[1])
			PrintErorr(err)
		case "changePriority":
			if len(filds) < 3 {
				PrintErorr(err)
				continue
			}
			err = changePriority(&List, filds[1], filds[2])
			PrintErorr(err)
		case "changeStatus":
			if len(filds) < 3 {
				PrintErorr(err)
				continue
			}
			err = changeStatus(&List, filds[1], filds[2])
			PrintErorr(err)
		case "filterByStatus":
			if len(filds) < 2 {
				PrintErorr(err)
				continue
			}
			err = filterByStatus(List, filds[1])
			PrintErorr(err)
		case "filterByPriority":
			if len(filds) < 2 {
				PrintErorr(err)
				continue
			}
			err = filterByPriority(List, filds[1])
			PrintErorr(err)
		case "list":
			err = printTask(List)
			PrintErorr(err)
		case "search":
			if len(filds) < 2 {
				PrintErorr(err)
				continue
			}
			err = search(List, filds[1])
			PrintErorr(err)
			continue
		case "reset":
			err = reset(&List)
		case "exit":
			fmt.Println("Пока")
			return
		case "help":
			help()
		default:
			PrintErorr(err)
			help()
			continue
		}

	}

}

func addTask(List *map[string]Task, name string, priority string, status string) error {
	if _, ok := (*List)[name]; ok {
		return errors.New("Такая задача уже есть!")
	}

	if status != "todo" && status != "progress" && status != "done" {
		return errors.New("Неправильно введена команда")
	}
	if priority != "low" && priority != "high" {
		return errors.New("Неправильно введена команда")
	}
	(*List)[name] = Task{
		Priority: priority,
		Status:   status,
	}
	Save(*List, "file")
	return nil

}
func removeTask(List *map[string]Task, name string) error {
	if _, ok := (*List)[name]; !ok {
		return errors.New("Нельзя удалить не существующую задачу")
	}
	if (*List)[name].Status == "progress" {
		return errors.New("Задача в статусе выполнения")

	}
	delete(*List, name)
	Save(*List, "file")
	return nil
}
func changePriority(List *map[string]Task, name string, priority string) error {
	if _, ok := (*List)[name]; !ok {
		return errors.New("Такой задачи не существуществует")
	}
	if priority != "low" && priority != "high" {
		return errors.New("Неправильно введена команда")
	}
	if (*List)[name].Priority == priority {
		return errors.New("Введен тот же приоритет")
	}
	Task1 := Task{
		Priority: priority,
		Status:   (*List)[name].Status,
	}
	(*List)[name] = Task1
	Save(*List, "file")
	return nil
}

func changeStatus(List *map[string]Task, name string, status string) error {
	if _, ok := (*List)[name]; !ok {
		return errors.New("Такой задачи не существуществует")
	}
	if status != "todo" && status != "progress" && status != "done" {
		return errors.New("Неправильно введена команда")
	}
	if (*List)[name].Status == status {
		return errors.New("Введен тот же приоритет")
	}

	Task1 := Task{
		Priority: (*List)[name].Priority,
		Status:   status,
	}
	(*List)[name] = Task1
	Save(*List, "file")
	return nil
}
func printTask(List map[string]Task) error {
	if len(List) == 0 {
		return errors.New("Список задач пуст")
	}
	for k, v := range List {
		fmt.Println(k, " - ", v.Status, " - ", v.Priority)
	}
	return nil
}
func PrintErorr(e error) {
	if e != nil {
		fmt.Println("Произошла ошибка: ", e, "!!!")
		fmt.Println("help--список команд")
	}
}
func search(List map[string]Task, name string) error {
	if _, ok := List[name]; !ok {
		return errors.New("Такой задачи нет")
	}
	fmt.Println(name, " - ", List[name].Status, " - ", List[name].Priority)
	return nil

}
func filterByStatus(List map[string]Task, status string) error {
	if status != "todo" && status != "progress" && status != "done" {
		return errors.New("Неправильно введена команда")
	}
	for k, v := range List {
		if v.Status == status {
			fmt.Println(k, " - ", v.Status, " - ", v.Priority)
		}
	}
	return nil
}
func filterByPriority(List map[string]Task, priority string) error {
	if priority != "low" && priority != "high" {
		return errors.New("Неправильно введена команда")
	}
	for k, v := range List {
		if v.Priority == priority {
			fmt.Println(k, " - ", v.Status, " - ", v.Priority)
		}
	}
	return nil
}
func reset(List *map[string]Task) error {
	clearMap := map[string]Task{}
	scaner := bufio.NewScanner(os.Stdin)
	fmt.Println("Удалить все? y/n")
	fmt.Print("> ")
	if ok := scaner.Scan(); !ok {
		return errors.New("Ошибка ввода")
	}
	text := scaner.Text()
	switch text {
	case "y":
		*List = clearMap
	case "n":
		fmt.Println("не удалено")
	default:
		return errors.New("Ошибка ввода")
	}
	Save(*List, "file")
	return nil
}
func Save(tl map[string]Task, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return errors.New("Произошла ошибка сохранения файла")
	}
	encoder := gob.NewEncoder(file)
	encoder.Encode(tl)
	file.Close()
	return nil
}
func Load(tl *map[string]Task, filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return errors.New("Произошла ошибка загрузки файла")
	}
	decoder := gob.NewDecoder(file)
	decoder.Decode(tl)
	file.Close()
	return nil
}
func help() {
	fmt.Println("------------------------------")
	fmt.Println("1.add {name} {low||high} {todo||progress||done}---создать задачу")
	fmt.Println("2.remove {name}---удалить задачу")
	fmt.Println("3.changePriority {name} {low||high}--- изменить приоритет задачи")
	fmt.Println("4.changeStatus {name} {todo||progress||done}---изменить статус задачи")
	fmt.Println("5.filterByStatus {todo||progress||done}---фильтрация по статусу")
	fmt.Println("6.filterByPriority {low||high}---фильтрация по приоритету ")
	fmt.Println("7.search {name} ---поиск задачи")
	fmt.Println("8.list---вывести задачи")
	fmt.Println("9.reset---удаляет все задачи")
	fmt.Println("10.exit---закрыть программу")
	fmt.Println("help--список команд")
	fmt.Println("------------------------------")
	fmt.Println("Привет")

}
