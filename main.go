package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Activity struct {
	// Структура данных для задач.
	Id             int64
	Name           string
	Description    string
	CreationDate   time.Time
	TimeSpent      int64
	ParentActivity string
	Status         string
}

func (s Activity) String() string {
	// Преобразование в строку.
	result := fmt.Sprintf(
		"Задача: %d \n Имя: %s \n Описание: %s \n Создана: %s \n Потрачено ввремени: %d \n Является подзадачей: %s \n Статус: %s \n",
		s.Id,
		s.Name,
		s.Description,
		s.CreationDate,
		s.TimeSpent,
		s.ParentActivity,
		s.Status,
	)
	return result
}

func main() {
	var task_pool []Activity
	fmt.Println("Добро пожаловать в трекер задач!")
	next_id := 1
	for {
		fmt.Println("Выберите действие.")
		fmt.Println("1. Добавить задачу.")
		fmt.Println("2. Показать все задачи.")
		fmt.Println("3. Удаление задачи.")
		fmt.Println("4. Показать актуальные задачи.")
		fmt.Println("5. Закрыть задачу.")

		fmt.Println("0. Выход.")
		fmt.Println("Чтобы выбрать действие введите число, например 1 и нажмите Enter.")
		var action_number int64
		fmt.Fscan(os.Stdin, &action_number)
		switch action_number {
		case 1:
			current_task := createTask(int64(next_id))
			task_pool = append(task_pool, current_task)
			next_id++
		case 2:
			for i := 0; i < len(task_pool); i++ {
				fmt.Println(task_pool[i].String())
				fmt.Println()
			}
		case 3:
			fmt.Println("Удаление задачи.")
			deleteTask(task_pool)
		case 4:
			fmt.Println("Выводим список задач.")
			for i := 0; i < len(task_pool); i++ {
				if task_pool[i].Status != "Deleted" && task_pool[i].Status != "Done" {
					fmt.Println(task_pool[i].String())
					fmt.Println()
				}
			}
		case 5:
			fmt.Println("Закрытие задачи.")
			closeTask(task_pool)
		case 0:
			fmt.Println("Завершаем работу.")
			os.Exit(0)
		}
		fmt.Println()
	}
}

func createTask(Id int64) Activity {
	// Создание задачи.
	fmt.Println("Вы выбрали добавление задачи.")
	reader := bufio.NewReader(os.Stdin)
	var name string
	var description string
	var parent string

	fmt.Println("Как называется Ваша задача?")
	name, err1 := reader.ReadString('\n')
	if err1 != nil {
		fmt.Print(err1.Error())
	}
	name = strings.TrimSpace(name)

	fmt.Println("Опишите Вашу задачу.")
	description, err2 := reader.ReadString('\n')
	if err2 != nil {
		fmt.Print(err2.Error())
	}
	description = strings.TrimSpace(description)

	fmt.Println("Укажите родителя задачи. Если его нет, то отправьте пустую строку.")
	parent, err3 := reader.ReadString('\n')
	if err3 != nil {
		fmt.Print(err3.Error())
	}
	parent = strings.TrimSpace(parent)

	new_task := Activity{
		Id:             Id,
		Name:           name,
		Description:    description,
		TimeSpent:      0,
		ParentActivity: parent,
		CreationDate:   time.Now(),
		Status:         "Active",
	}
	return new_task
}

func deleteTask(DataList []Activity) {
	// Удаление элемента из списка.
	fmt.Println("Вы выбрали удаление задачи.")
	fmt.Println("Укажите номер задачи, которую хотите удалить.")
	var task_number int64
	fmt.Fscan(os.Stdin, &task_number)
	fmt.Printf("Удаление задачи %d", task_number)
	found := false
	for i := 0; i < len(DataList); i++ {
		if DataList[i].Id == task_number {
			DataList[i].Status = "Deleted"
			found = true
			break
		}
	}
	if found {
		fmt.Println("Задача помечена как удалённая.")
	} else {
		fmt.Println("Такой задачи не существует.")
	}
}

func closeTask(DataList []Activity) {
	// Удаление элемента из списка.
	fmt.Println("Вы выбрали закрытие задачи.")
	fmt.Println("Укажите номер задачи, которую хотите закрыть.")
	var task_number int64
	fmt.Fscan(os.Stdin, &task_number)
	fmt.Printf("Закрытие задачи %d", task_number)
	found := false
	for i := 0; i < len(DataList); i++ {
		if DataList[i].Id == task_number {
			DataList[i].Status = "Done"
			found = true
			break
		}
	}
	if found {
		fmt.Println("Задача помечена как закрытая.")
	} else {
		fmt.Println("Такой задачи не существует.")
	}
}
