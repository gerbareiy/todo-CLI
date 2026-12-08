package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func addToTodoList(stdinScanner *bufio.Scanner) {
	file, err := os.OpenFile("todo.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	for {
		fmt.Println("Enter the task to add to the Todo List:")

		if !stdinScanner.Scan() {
			fmt.Println("Error reading input.")
			return
		}

		task := stdinScanner.Text()
		if strings.TrimSpace(task) == "" {
			fmt.Println("Task cannot be empty. Please try again.")
			continue
		}

		if _, err := file.WriteString(task + "\n"); err != nil {
			fmt.Println("Error writing to file:", err)
			fmt.Println("Press Enter to continue...")
			if !stdinScanner.Scan() {
				fmt.Println("Error reading input.")
			}
			return
		}

		fmt.Println("Task added to the Todo List.")
		return
	}
}

func viewTodoList() {
	file, err := os.Open("todo.txt")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("Todo List is empty.")
		return
	}
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	isEmpty := true
	for i := 1; scanner.Scan(); i++ {
		if i == 1 {
			fmt.Println("Todo List:")
		}
		task := scanner.Text()
		fmt.Printf("%d. %s\n", i, task)
		isEmpty = false
	}
	err = scanner.Err()
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	if isEmpty {
		fmt.Println("Todo List is empty.")
	}
}

func removeFromTodoList(stdinScanner *bufio.Scanner) {
	var tasks []string

	file, err := os.OpenFile("todo.txt", os.O_RDONLY, 0644)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("Todo List is empty.")
		return
	}
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		tasks = append(tasks, scanner.Text())
	}
	err = scanner.Err()
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("Todo List is empty.")
		return
	}

	viewTodoList()

	fmt.Println("Type the number of the task you want to remove:")
	if !stdinScanner.Scan() {
		fmt.Println("Error reading input.")
		return
	}
	taskNumber, err := strconv.Atoi(stdinScanner.Text())
	if err != nil {
		fmt.Println("Invalid input. Please enter a valid task number.")
		return
	}

	if taskNumber < 1 || taskNumber > len(tasks) {
		fmt.Println("Invalid task number.")
		return
	}

	tasks = append(tasks[:taskNumber-1], tasks[taskNumber:]...)
	content := strings.Join(tasks, "\n")
	if len(tasks) > 0 {
		content += "\n"
	}
	err = os.WriteFile("todo.txt", []byte(content), 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}
	fmt.Println("Task removed from the Todo List.")
}

func main() {
	stdinScanner := bufio.NewScanner(os.Stdin)

	wantToExit := false
	for !wantToExit {
		fmt.Println("Enter a command:")
		fmt.Println("1. Exit")
		fmt.Println("2. Add to Todo List")
		fmt.Println("3. View Todo List")
		fmt.Println("4. Remove from Todo List")

		if !stdinScanner.Scan() {
			fmt.Println("Error reading input. Exiting...")
			return
		}
		enterResult := stdinScanner.Text()

		switch enterResult {
		case "1":
			wantToExit = true
		case "2":
			addToTodoList(stdinScanner)
		case "3":
			viewTodoList()
		case "4":
			removeFromTodoList(stdinScanner)
		default:
			fmt.Println("Invalid command. Please try again.")
		}
	}
}
