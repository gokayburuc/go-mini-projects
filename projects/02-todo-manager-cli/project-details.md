# TodoManagerCLI

A **command-line task manager** written in **Go**, designed to help you organize, track, and manage your tasks efficiently. This project is part of a **multi-repository** structure, where each project is organized under the `projects` directory.

---

## ✨ Features

- **Add Tasks**: Create new tasks with a name, detail, and topic.
- **View Tasks**: Display a single task by its ID.
- **View All Tasks**: List all tasks in a concise format.
- **Delete Tasks**: Remove tasks by their ID.
- **Edit Tasks**: Update task details, name, or topic.
- **Persistent Storage**: Tasks are saved to and loaded from a JSON file (`tasks.json`).

---

## 📦 Installation

1. **Clone the repository**:

  ```bash
   git clone https://github.com/yourusername/your-repo.git
   cd your-repo
  ```

1. **Navigate to the TodoManagerCLI project**:

  ```bash
   cd projects/02-todo-manager-cli
  ```

1. **Build the project**:

  ```bash
   go build -o todomanagercli
  ```

1. **Run the application**:

  ```bash
   ./todomanagercli
  ```

---

## 🚀 Usage

### Menu Options

| Option | Description                 |
| ------ | --------------------------- |
| 1      | Add a new task              |
| 2      | View a specific task by ID  |
| 3      | View all tasks              |
| 4      | Delete a task by ID         |
| 5      | Edit an existing task by ID |
| 6      | Exit the application        |

---

### Example Workflow

1. **Add a Task**:

- Select option `1` from the menu.
- Enter the task name, detail, and topic when prompted.

1. **View a Task**:

- Select option `2` from the menu.
- Enter the task ID to view its details.

1. **View All Tasks**:

- Select option `3` from the menu to list all tasks.

1. **Delete a Task**:

- Select option `4` from the menu.
- Enter the task ID to delete it.

1. **Edit a Task**:

- Select option `5` from the menu.
- Enter the task ID and update the fields as needed.

---

## 📂 Project Structure

```
.
├── archive/
│   └── vibeTodoManager.bak
├── go.mod
├── main.go
├── projects/
│   ├── 01-simple-calculator/
│   │   ├── dead-simple-calculator.go
│   │   └── stringChecker.go
│   └── 02-todo-manager-cli/
│       └── todo-manager.go
├── README.md
└── tasks.json
```

---

## 🛠️ Technologies Used

- **Language**: [Go (Golang)](https://golang.org/)
- **File Format**: JSON for task storage
- **Dependencies**: Standard Go library (no external dependencies)

---

## 📝 Task Structure

Each task is represented as a JSON object with the following fields:

```json
{
  "taskID": 1,
  "taskName": "Example Task",
  "taskDetail": "This is an example task detail.",
  "taskTopic": "Work"
}
```

---

## 🔧 Configuration

- The default file for storing tasks is `tasks.json`.
- You can modify the file path in the `NewTaskManager` function call in `todo-manager.go`.

---

## 🤝 Contributing

Contributions are welcome! Feel free to open an issue or submit a pull request.
