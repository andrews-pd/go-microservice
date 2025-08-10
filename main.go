package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type TaskService struct {
	DB          *sql.DB
	TaskChannel chan Task
}

func (t *TaskService) CreateTask(ts Task) error {
	query := "INSERT INTO tasks (id, title, description, status, created_at) VALUES (?, ?, ?, ?, ?)"
	_, err := t.DB.Exec(query, ts.ID, ts.Title, ts.Description, ts.Status, ts.CreatedAt)
	return err
}

func (t *TaskService) UpdateTaskStatus(ts Task) error {
	query := "UPDATE tasks SET status = ? WHERE id = ?"
	_, err := t.DB.Exec(query, ts.Status, ts.ID)
	return err
}

func (t *TaskService) ListTasks() ([]Task, error) {
	query := "SELECT id, title, description, status, created_at FROM tasks"
	rows, err := t.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var ts Task
		if err := rows.Scan(&ts.ID, &ts.Title, &ts.Description, &ts.Status, &ts.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, ts)
	}
	return tasks, nil
}

func (t *TaskService) ProcessTasks() {
	for task := range t.TaskChannel {
		log.Printf("Processing task: %+v\n", task)
		time.Sleep(5 * time.Second) // Simulate processing time
		task.Status = "completed"
		if err := t.UpdateTaskStatus(task); err != nil {
			log.Printf("Error updating task status: %v\n", err)
			continue
		}
		log.Printf("Task processed: %+v\n", task)
	}
}

func (t *TaskService) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	var task Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	task.CreatedAt = time.Now()
	task.Status = "pending"
	if err := t.CreateTask(task); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	t.TaskChannel <- task // send task to processing channel
	w.WriteHeader(http.StatusCreated)
}

func (t *TaskService) HandleListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := t.ListTasks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func main() {
	db, err := sql.Open("sqlite3", "./tasks.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	taskService := &TaskService{
		DB:          db,
		TaskChannel: make(chan Task, 100), // Buffered channel for task processing
	}

	go taskService.ProcessTasks() // Start processing tasks in a separate goroutine

	http.HandleFunc("POST /tasks", taskService.HandleCreateTask)
	http.HandleFunc("GET /tasks", taskService.HandleListTasks)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
