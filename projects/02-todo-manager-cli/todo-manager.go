package todomanagercli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Task represents a single task
type Task struct {
	TaskID     int16  `json:"taskID"`
	TaskName   string `json:"taskName"`
	TaskDetail string `json:"taskDetail"`
	TaskTopic  string `json:"taskTopic"`
}

// Task Manager - Holds all tasks and assigns next available ID
type TaskManager struct {
	Tasks    []Task
	NextID   int16
	FilePath string
}

// initialize a task manager with script start
func NewTaskManager(filePath string) *TaskManager {
	return &TaskManager{
		Tasks:    []Task{},
		NextID:   1,
		FilePath: filePath,
	}
}

// save task method - Saves tasks to a JSON File
func (tm *TaskManager) SaveTasks() error {
	data, err := json.MarshalIndent(tm.Tasks, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(tm.FilePath, data, 0644)
}

// loadTasks - Load tasks from a JSON File
func (tm *TaskManager) loadTasks() error {
	if _, err := os.Stat(tm.FilePath); os.IsNotExist(err) {
		return nil
	}

	data, err := os.ReadFile(tm.FilePath)

	if err != nil {
		return err
	}

	return json.Unmarshal(data, &tm.Tasks)
}

// Add tasks
func (tm *TaskManager) AddTask() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter Taskname:")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

<<<<<<< HEAD
	fmt.Print("Enter task detail")
	detail, _ := reader.ReadString('\n')
	detail = strings.TrimSpace(detail)

	fmt.Print("Enter Task Topic:")
=======
	fmt.Println("Enter task detail:")
	detail, _ := reader.ReadString('\n')
	detail = strings.TrimSpace(detail)

	fmt.Println("Enter Task Topic:\n")
>>>>>>> 1f9ee8406eba7908aa045f718d9d079c357064c7
	topic, _ := reader.ReadString('\n')
	topic = strings.TrimSpace(topic)

	newTask := Task{
		TaskID:     tm.NextID,
		TaskName:   name,
		TaskDetail: detail,
		TaskTopic:  topic,
	}

	tm.Tasks = append(tm.Tasks, newTask)
	tm.NextID++ // increase the id number +1
	fmt.Println("Task added Succesfully!")
}

// ViewTasks
func (tm *TaskManager) ViewTask() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter task ID to view:")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	id, err := strconv.Atoi(idStr)
	// TODO: check the difference between strconv.Atoi and strconv.ParseInt
	// id, err := strconv.ParseInt(idStr, 10, 0)

	if err != nil {
		fmt.Println("Invalid ID. Please enter a number.")
		return
	}

	for _, task := range tm.Tasks {
		if int(task.TaskID) == id {
			fmt.Printf("ID: %d\nName: %s\nDetail: %s\nTopic: %s\n",
				task.TaskID, task.TaskName, task.TaskDetail, task.TaskTopic)
			return
		}
	}
	fmt.Println("Task not found.")
}

<<<<<<< HEAD
=======
// ViewAllTasks views all tasks
func (tm *TaskManager) ViewAllTasks() {
	if len(tm.Tasks) == 0 {
		fmt.Println("No tasks available.")
		return
	}
	for _, task := range tm.Tasks {
		fmt.Printf("ID: %d | Name: %s | Topic: %s\n",
			task.TaskID, task.TaskName, task.TaskTopic)
	}
}

>>>>>>> 1f9ee8406eba7908aa045f718d9d079c357064c7
// DeleteTask - Deletes a task by ID
func (tm *TaskManager) DeleteTask() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter task ID to delete: ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	// TODO : difference between strconv.Atoi and strconv.ParseInt
	id, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Println("Invalid ID. Please enter a number.")
		return
	}

	for i, task := range tm.Tasks {
		if int(task.TaskID) == id {
			tm.Tasks = append(tm.Tasks[:i], tm.Tasks[i+1:]...)
			fmt.Println("Task deleted succesfully")
			return
		}
	}

	fmt.Println("Task not found.")
}
<<<<<<< HEAD
=======

// EditTask - Edits task a by ID
func (tm *TaskManager) EditTask() {
	// WARN:uses active reader as pointer
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter task ID to edit:")

	// WARN: use single quote as much as possible with reader method
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	// converts idStr from string into int16
	id, err := strconv.Atoi(idStr)

	// err check
	if err != nil {
		// NOTE: if user enters a string except digit works this branch
		fmt.Println("Invalid ID. Please enter a valid number")
	}

	for i, task := range tm.Tasks {
		if int(task.TaskID) == id {
			fmt.Printf("Current Name: %s\n", task.TaskName)

			fmt.Print("Enter new name(leave blank to keep current name)")

			// name edit
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			// INFO: if name is empty works this branch
			if name == "" {
				name = task.TaskName
			}

			fmt.Printf("Current Detail: %s\n", task.TaskDetail)

			fmt.Print("Enter new detail (leave blank to keep current details)")

			// detail

			detail, _ := reader.ReadString('\n')
			detail = strings.TrimSpace(detail)

			if detail == "" {
				detail = task.TaskDetail
			}

			// topic
			fmt.Printf("Current Topic: %s\n", task.TaskTopic)

			fmt.Print("Enter new topic (leave blank to keep current):")

			topic, _ := reader.ReadString('\n')
			topic = strings.TrimSpace(topic)

			if topic == "" {
				topic = task.TaskTopic
			}

			// NOTE: goes to task with index number i and updates the values with the new entered values
			tm.Tasks[i] = Task{
				TaskID:     task.TaskID,
				TaskName:   name,
				TaskDetail: detail,
				TaskTopic:  topic,
			}

			fmt.Println("Task updated succesfully")
			return
		}
	}

	// if loop is broken then works this branch out of scope
	fmt.Println("Task not found")

}

// ShowMenu displays the CLI menu
func ShowMenu() {
	fmt.Println("\n--- CLI Task Manager ---")
	fmt.Println("1. Add Task")
	fmt.Println("2. View Task")
	fmt.Println("3. View All Tasks")
	fmt.Println("4. Delete Task")
	fmt.Println("5. Edit Task")
	fmt.Println("6. Exit")
	fmt.Print("Choose an option: ")
}

func ExecuteTodoManagerCLI() {
	// creates a new Task manager with tasks.json
	tm := NewTaskManager("tasks.json")

	// TODO: check the shorthand abbrevations
	if err := tm.loadTasks(); err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
	}

	for {
		ShowMenu()
		reader := bufio.NewReader(os.Stdin)
		option, _ := reader.ReadString('\n')
		option = strings.TrimSpace(option)

		switch option {
		case "1":
			tm.AddTask()
			tm.SaveTasks()
		case "2":
			tm.ViewTask()
		case "3":
			tm.ViewAllTasks()
		case "4":
			tm.DeleteTask()
			tm.SaveTasks()
		case "5":
			tm.EditTask()
			tm.SaveTasks()
		case "6":
			fmt.Println("Exiting: ")
			return
		default:
			fmt.Println("Invalid option. Please try again")
		}
	}

}

// HACK: alternative writing - write without loop
>>>>>>> 1f9ee8406eba7908aa045f718d9d079c357064c7
