package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	addTitle := addCmd.String("title", "", "Название задачи (обязательно)")
	addPriority := addCmd.String("priority", "", "Важность задачи (низкая, средняя, важная)")

	listCmd := flag.NewFlagSet("list", flag.ExitOnError)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	store, err := NewTaskStore("tasks.json")
	if err != nil {
		fmt.Printf("Ошибка файла tasks.json: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "add":
		addCmd.Parse(os.Args[2:])
		if *addTitle == "" {
			fmt.Println("Ошибка: название обязательно")
			addCmd.Usage()
			os.Exit(1)
		}
		task, err := store.AddTask(*addTitle, *addPriority)
		if err != nil {
			fmt.Printf("Ошибка добавления задачи: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Задача успешно добавлена!\n")
		fmt.Printf("ID: %d\n", task.ID)
		fmt.Printf("Название: %s\n", task.Title)
		fmt.Printf("Статус: %s\n", task.Status)
		fmt.Printf("Приоритет: %s\n", task.Priority)

	case "list":
		listCmd.Parse(os.Args[2:])
		tasks := store.GetAllTasks()

		if len(tasks) == 0 {
			fmt.Println("Список задач пуст")
			return
		}

		fmt.Println("┌─────┬──────────────────────────────┬────────────┬──────────┐")
		fmt.Println("│ ID  │ Название                     │ Статус     │ Приоритет│")
		fmt.Println("├─────┼──────────────────────────────┼────────────┼──────────┤")

		for _, task := range tasks {
			fmt.Printf("│ %-3d │ %-28s │ %-10s │ %-8s │\n",
				task.ID,
				truncate(task.Title, 28),
				task.Status,
				task.Priority)
		}
		fmt.Println("└─────┴──────────────────────────────┴────────────┴──────────┘")

	default:
		fmt.Printf("Неизвестная команда: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func printUsage() {
	fmt.Println("Использование: task tracker <command> [options]")
	fmt.Println("\nКомманды:")
	fmt.Println("  add     Добавить новую задачу")
	fmt.Println("  list    Список всех задач")
	fmt.Println("\nПримеры:")
	fmt.Println("  tasktracker add -title \"Buy milk\" -priority high")
	fmt.Println("  tasktracker list")
}
