package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	Title  string `json:"title"`
	IsDone bool   `json:"isDone"`
	UserID string `json:"userId"`
}

func saveTasks(tasks []Task) error { // преобразует GO в JSON и кладет в файл tasks.json

	jsonData, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	return os.WriteFile("tasks.json", jsonData, 0644)
}

func loadTasks() ([]Task, error) { // проверка фвйла на ошибку и преобразует обратно JSON в структуру

	jsonData, err := os.ReadFile("tasks.json")
	if err != nil {
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(jsonData, &tasks)
	if err != nil {
		return nil, err
	}
	return tasks, nil

}

func printTasks(tasks []Task, users map[string]string) { // проверяет совподает имя или нет и на выполнение задания

	for i, task := range tasks {

		name, ok := users[task.UserID]
		if !ok {
			name = "Неизвестный"
		}

		if task.IsDone {
			fmt.Printf("✅ Задача #%d, %s, %s\n", i+1, task.Title, name)
		} else {
			fmt.Printf("⬜ Задача #%d, %s, %s\n", i+1, task.Title, name)
		}

	}

}

func addTask(tasks []Task, title string, userID string) ([]Task, error) { // проверяет если нет задачи "пустая строка" выводит ошибку или добовляет задачу
	if title == "" {
		return tasks, fmt.Errorf("Название задачи не может быть пустым")
	}
	tasks = append(tasks, Task{Title: title, UserID: userID, IsDone: false})
	return tasks, nil
}

func completeTask(task *Task) { // задача выполнена

	task.IsDone = true

}

func deleteTask(tasks []Task, number int) ([]Task, error) { // удоляет задачу и проверяет по номеру если нет задачт то выводит ошибку
	if number < 1 || number > len(tasks) {
		return tasks, fmt.Errorf("задача не найдена")
	}

	i := number - 1
	tasks = append(tasks[:i], tasks[i+1:]...)
	return tasks, nil

}

func main() {

	tasks := []Task{}

	tasks, err := addTask(tasks, "", "a001")
	if err != nil {
		fmt.Println("Ошибка: ", err)
	}

	tasks, _ = addTask(tasks, "Купить продукты", "a001")
	tasks, _ = addTask(tasks, "Позвонить врачу", "i002")
	tasks, _ = addTask(tasks, "Выкинуть мусор", "m003")
	tasks, _ = addTask(tasks, "Тестовая задача", "0000")

	completeTask(&tasks[1])

	users := map[string]string{
		"a001": "Андрей",
		"i002": "Иван",
		"m003": "Мария",
	}
	for key, value := range users {

		fmt.Printf("ID: %s - Имя: %s\n", key, value)

	}

	printTasks(tasks, users)

	err = saveTasks(tasks)
	if err != nil {
		fmt.Println("Ошибка сохранения:", err)
	} else {
		fmt.Println("Задачи сохранены в tasks.json")
	}

	fmt.Println("\n--- Загружаем задачи из файла ---")
	loaded, err := loadTasks()
	if err != nil {
		fmt.Println("Ошибка загрузки:", err)
	} else {
		printTasks(loaded, users)
	}

	tasks, err = deleteTask(tasks, 2)
	if err != nil {
		fmt.Println("Ошибка:", err)
	}
	printTasks(tasks, users)

}
