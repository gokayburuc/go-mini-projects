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

	fmt.Print("Enter task detail")
	detail, _ := reader.ReadString('\n')
	detail = strings.TrimSpace(detail)

	fmt.Print("Enter Task Topic:")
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
