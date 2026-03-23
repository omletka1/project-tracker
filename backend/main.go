package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// --- СТРУКТУРЫ ДАННЫХ ---

type User struct {
	ID       int    `db:"id" json:"id"`
	Name     string `db:"name" json:"name"`
	Role     string `db:"role" json:"role"`
	Password string `db:"password" json:"-"`
}

type LoginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type Project struct {
	ID          int    `db:"id" json:"id"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
	OwnerID     int    `db:"owner_id" json:"owner_id"`
	CreatedAt   string `db:"created_at" json:"created_at"`
}

type Task struct {
	ID          int       `db:"id" json:"id"`
	ProjectID   int       `db:"project_id" json:"project_id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	Status      string    `db:"status" json:"status"`
	Priority    string    `db:"priority" json:"priority"`
	AssigneeID  int       `db:"assignee_id" json:"assignee_id"`
	DueDate     time.Time `db:"due_date" json:"due_date"` // Используем time.Time для валидации
	CreatedAt   string    `db:"created_at" json:"created_at"`
	UpdatedAt   string    `db:"updated_at" json:"updated_at"`
}

// Вспомогательная структура для парсинга JSON (так как из JS дата летит строкой)
type TaskJSON struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	AssigneeID  int    `json:"assignee_id"`
	DueDate     string `json:"due_date"`
}

type Comment struct {
	ID        int    `db:"id" json:"id"`
	TaskID    int    `db:"task_id" json:"task_id"`
	UserID    int    `db:"user_id" json:"user_id"`
	UserName  string `db:"user_name" json:"user_name"`
	Text      string `db:"text" json:"text"`
	CreatedAt string `db:"created_at" json:"created_at"`
}

type TaskHistory struct {
	ID        int    `db:"id" json:"id"`
	TaskID    int    `db:"task_id" json:"task_id"`
	Field     string `db:"field" json:"field"`
	OldValue  string `db:"old_value" json:"old_value"`
	NewValue  string `db:"new_value" json:"new_value"`
	ChangedBy int    `db:"changed_by" json:"changed_by"`
	UserName  string `db:"user_name" json:"user_name"`
	ChangedAt string `db:"changed_at" json:"changed_at"`
}

var db *sqlx.DB

func main() {
	dsn := "host=postgres port=5432 user=postgres password=1234 dbname=tracker sslmode=disable"
	var err error
	db, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	r := mux.NewRouter()

	// --- 1. Сначала ПУТИ БЕЗ ПАРАМЕТРОВ (Конкретные) ---
	r.HandleFunc("/tasks/my", getMyTasks).Methods("GET")
	r.HandleFunc("/users", getUsers).Methods("GET")
	r.HandleFunc("/login", login).Methods("POST")
	r.HandleFunc("/projects", getProjects).Methods("GET")
	r.HandleFunc("/projects", createProject).Methods("POST")

	// --- 2. Затем ПУТИ С ПАРАМЕТРАМИ ({id}) ---
	// Проекты
	r.HandleFunc("/projects/{id}", updateProject).Methods("PUT")
	r.HandleFunc("/projects/{id}", deleteProject).Methods("DELETE")
	r.HandleFunc("/projects/{id}/tasks", getProjectTasks).Methods("GET")
	r.HandleFunc("/projects/{id}/tasks", createTask).Methods("POST")

	// Задачи
	r.HandleFunc("/tasks/{id}", getTask).Methods("GET")
	r.HandleFunc("/tasks/{id}", updateTask).Methods("PUT")
	r.HandleFunc("/tasks/{id}", deleteTask).Methods("DELETE")
	r.HandleFunc("/tasks/{id}/comments", getTaskComments).Methods("GET")
	r.HandleFunc("/tasks/{id}/comments", createTaskComment).Methods("POST")
	r.HandleFunc("/tasks/{id}/history", getTaskHistory).Methods("GET")

	// Комментарии
	r.HandleFunc("/comments/{id}", deleteComment).Methods("DELETE")
	r.HandleFunc("/comments/{id}", updateComment).Methods("PUT")

	// --- 3. В САМОМ КОНЦЕ СТАТИКА ---
	// Это важно: если роутер дошел сюда, значит это запрос к файлу, а не к API
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./frontend/")))

	log.Println("Server started on :8080")
	// Используем лог для ListenAndServe, чтобы видеть ошибки запуска
	log.Fatal(http.ListenAndServe(":8080", r))
}

// --- ХЕНДЛЕРЫ ПОЛЬЗОВАТЕЛЕЙ ---

func getUsers(w http.ResponseWriter, r *http.Request) {
	users := []User{}
	err := db.Select(&users, "SELECT id, name, role FROM users")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(users)
}

func login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	var user User
	err := db.Get(&user, "SELECT * FROM users WHERE name=$1", req.Name)
	if err != nil || user.Password != req.Password {
		http.Error(w, "unauthorized", 401)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"id": user.ID, "name": user.Name, "role": user.Role})
}

// --- ХЕНДЛЕРЫ ПРОЕКТОВ ---

func getProjects(w http.ResponseWriter, r *http.Request) {
	projects := []Project{}
	err := db.Select(&projects, "SELECT * FROM projects ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(projects)
}

func createProject(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin", "member")
	if !ok {
		return
	}

	var p Project
	json.NewDecoder(r.Body).Decode(&p)
	query := `INSERT INTO projects (name, description, owner_id) VALUES ($1,$2,$3) RETURNING id`
	err := db.QueryRow(query, p.Name, p.Description, user.ID).Scan(&p.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(p)
}

func deleteProject(w http.ResponseWriter, r *http.Request) {
	_, ok := requireRole(w, r, "admin")
	if !ok {
		return
	}

	params := mux.Vars(r)
	projectID := params["id"]

	tx, err := db.Beginx()
	if err != nil {
		http.Error(w, "Ошибка транзакции", 500)
		return
	}
	defer tx.Rollback()

	// 1. Проверяем наличие АКТИВНЫХ задач (ТЗ)
	var activeCount int
	err = tx.Get(&activeCount, "SELECT count(*) FROM tasks WHERE project_id = $1 AND status IN ('todo', 'in_progress')", projectID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if activeCount > 0 {
		http.Error(w, "Нельзя удалить проект с активными задачами", 400)
		return
	}

	// --- ВОТ СЮДА ДОБАВЛЯЕМ УДАЛЕНИЕ ЗАВИСИМОСТЕЙ ---

	// 2. Удаляем историю всех задач этого проекта
	_, err = tx.Exec(`DELETE FROM task_history WHERE task_id IN (SELECT id FROM tasks WHERE project_id = $1)`, projectID)
	if err != nil {
		http.Error(w, "Ошибка удаления истории: "+err.Error(), 500)
		return
	}

	// 3. Удаляем комментарии всех задач этого проекта
	_, err = tx.Exec(`DELETE FROM comments WHERE task_id IN (SELECT id FROM tasks WHERE project_id = $1)`, projectID)
	if err != nil {
		http.Error(w, "Ошибка удаления комментариев: "+err.Error(), 500)
		return
	}

	// 4. Теперь удаляем сами задачи (теперь они "чистые", без связей)
	_, err = tx.Exec("DELETE FROM tasks WHERE project_id = $1", projectID)
	if err != nil {
		http.Error(w, "Ошибка удаления задач: "+err.Error(), 500)
		return
	}

	// 5. И наконец — сам проект
	_, err = tx.Exec("DELETE FROM projects WHERE id = $1", projectID)
	if err != nil {
		http.Error(w, "Ошибка удаления проекта: "+err.Error(), 500)
		return
	}
	if activeCount > 0 {
		// Устанавливаем заголовок, что отправляем JSON
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest) // Код 400

		// Кодируем сообщение об ошибке в JSON
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Нельзя удалить проект: в нем остались незавершенные задачи (Нужно сделать / В процессе)",
		})
		return
	}
	// Фиксируем всё
	if err := tx.Commit(); err != nil {
		http.Error(w, "Ошибка Commit", 500)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// --- ХЕНДЛЕРЫ ЗАДАЧ (С ЛОГИКОЙ ТЗ) ---

func getProjectTasks(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	projectID := params["id"]

	// Получаем параметры из URL
	queryValues := r.URL.Query()
	status := queryValues.Get("status")
	priority := queryValues.Get("priority")
	assignee := queryValues.Get("assignee_id")
	search := queryValues.Get("search")
	dueBefore := queryValues.Get("due_before")
	dueAfter := queryValues.Get("due_after")

	limit := queryValues.Get("limit")
	offset := queryValues.Get("offset")

	// Базовый запрос
	sqlQuery := `SELECT * FROM tasks WHERE project_id = :project_id`
	argMap := map[string]interface{}{
		"project_id": projectID,
	}

	// Динамически добавляем фильтры
	if status != "" {
		sqlQuery += " AND status = :status"
		argMap["status"] = status
	}
	if priority != "" {
		sqlQuery += " AND priority = :priority"
		argMap["priority"] = priority
	}
	if assignee != "" {
		sqlQuery += " AND assignee_id = :assignee_id"
		argMap["assignee_id"] = assignee
	}
	if search != "" {
		sqlQuery += " AND title ILIKE :search" // ILIKE - поиск без учета регистра
		argMap["search"] = "%" + search + "%"
	}
	if dueBefore != "" {
		sqlQuery += " AND due_date <= :due_before"
		argMap["due_before"] = dueBefore
	}
	if dueAfter != "" {
		sqlQuery += " AND due_date >= :due_after"
		argMap["due_after"] = dueAfter
	}

	// Сортировка и пагинация
	sqlQuery += " ORDER BY created_at DESC"

	if limit != "" {
		sqlQuery += " LIMIT :limit"
		argMap["limit"], _ = strconv.Atoi(limit)
	} else {
		sqlQuery += " LIMIT 50" // По умолчанию
	}

	if offset != "" {
		sqlQuery += " OFFSET :offset"
		argMap["offset"], _ = strconv.Atoi(offset)
	}

	// Выполняем запрос через NamedQuery (удобно для динамических фильтров)
	rows, err := db.NamedQuery(sqlQuery, argMap)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.StructScan(&t); err != nil {
			log.Println(err)
			continue
		}
		tasks = append(tasks, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func createTask(w http.ResponseWriter, r *http.Request) {
	_, ok := requireRole(w, r, "admin", "member")
	if !ok {
		return
	}

	params := mux.Vars(r)
	var t Task
	json.NewDecoder(r.Body).Decode(&t)

	if !t.DueDate.IsZero() && t.DueDate.Before(time.Now().Truncate(24*time.Hour)) {
		http.Error(w, "due_date cannot be in the past", 400)
		return
	}

	err := db.QueryRow(`INSERT INTO tasks (project_id, title, description, status, priority, assignee_id, due_date) 
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		params["id"], t.Title, t.Description, t.Status, t.Priority, t.AssigneeID, t.DueDate).Scan(&t.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(t)
}

func updateTask(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin", "member")
	if !ok {
		return
	}

	params := mux.Vars(r)
	var old Task
	if err := db.Get(&old, "SELECT status, assignee_id FROM tasks WHERE id=$1", params["id"]); err != nil {
		http.Error(w, "not found", 404)
		return
	}

	var next Task
	json.NewDecoder(r.Body).Decode(&next)

	if (old.Status == "todo" && next.Status == "done") || (old.Status == "done" && next.Status == "todo") {
		http.Error(w, "Статус можно менять только на один шаг", 400)
		return
	}

	_, err := db.Exec(`UPDATE tasks SET title=$1, description=$2, status=$3, priority=$4, assignee_id=$5, due_date=$6, updated_at=NOW() WHERE id=$7`,
		next.Title, next.Description, next.Status, next.Priority, next.AssigneeID, next.DueDate, params["id"])
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if old.Status != next.Status {
		db.Exec(`INSERT INTO task_history (task_id, field, old_value, new_value, changed_by) VALUES ($1, 'status', $2, $3, $4)`,
			params["id"], old.Status, next.Status, user.ID)
	}
	w.WriteHeader(http.StatusOK)
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	_, ok := requireRole(w, r, "admin", "member")
	if !ok {
		return
	}
	params := mux.Vars(r)
	db.Exec("DELETE FROM tasks WHERE id=$1", params["id"])
	w.WriteHeader(http.StatusOK)
}

func getTask(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	var task Task
	err := db.Get(&task, "SELECT * FROM tasks WHERE id=$1", params["id"])
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	json.NewEncoder(w).Encode(task)
}

// --- КОММЕНТАРИИ ---

func createTaskComment(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin", "member")
	if !ok {
		return
	}
	params := mux.Vars(r)
	var c Comment
	json.NewDecoder(r.Body).Decode(&c)
	db.QueryRow(`INSERT INTO comments (task_id, user_id, text) VALUES ($1, $2, $3) RETURNING id`, params["id"], user.ID, c.Text).Scan(&c.ID)
	w.WriteHeader(http.StatusCreated)
}

func getTaskComments(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	comments := []Comment{}
	db.Select(&comments, "SELECT c.*, u.name as user_name FROM comments c JOIN users u ON c.user_id = u.id WHERE c.task_id = $1 ORDER BY c.created_at ASC", params["id"])
	json.NewEncoder(w).Encode(comments)
}

func deleteComment(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin", "member")
	if !ok {
		return
	}
	params := mux.Vars(r)

	var authorID int
	err := db.Get(&authorID, "SELECT user_id FROM comments WHERE id=$1", params["id"])
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}

	// ТЗ 5.3: Автор или админ
	if user.Role != "admin" && user.ID != authorID {
		http.Error(w, "forbidden", 403)
		return
	}
	db.Exec("DELETE FROM comments WHERE id=$1", params["id"])
	w.WriteHeader(http.StatusOK)
}

func getTaskHistory(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	history := []TaskHistory{}
	db.Select(&history, `SELECT h.*, COALESCE(u.name, 'Система') as user_name FROM task_history h 
	                     LEFT JOIN users u ON h.changed_by = u.id WHERE h.task_id = $1 ORDER BY h.changed_at DESC`, params["id"])
	json.NewEncoder(w).Encode(history)
}

// --- СЛУЖЕБНЫЕ ФУНКЦИИ ---

func getUserFromHeader(r *http.Request) (User, error) {
	idStr := r.Header.Get("X-User-Id")
	if idStr == "" {
		return User{}, fmt.Errorf("no id")
	}
	id, _ := strconv.Atoi(idStr)
	var u User
	err := db.Get(&u, "SELECT * FROM users WHERE id=$1", id)
	return u, err
}

func requireRole(w http.ResponseWriter, r *http.Request, allowed ...string) (User, bool) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, "unauthorized", 401)
		return User{}, false
	}
	for _, role := range allowed {
		if user.Role == role {
			return user, true
		}
	}
	http.Error(w, "forbidden", 403)
	return User{}, false
}
func validateStatusTransition(old, new string) error {
	if old == "todo" && new == "in_progress" {
		return nil
	}
	if old == "in_progress" && new == "done" {
		return nil
	}
	if old == "in_progress" && new == "todo" {
		return nil
	}
	if old == "done" && new == "in_progress" {
		return nil
	}
	if old == new {
		return nil
	}
	return fmt.Errorf("invalid transition")
}

func validateDueDate(dateStr string) error {
	due, _ := time.Parse("2006-01-02", dateStr)
	if due.Before(time.Now().Truncate(24 * time.Hour)) {
		return fmt.Errorf("due date in past")
	}
	return nil
}

func canDeleteComment(userRole string, userID int, authorID int) bool {
	return userRole == "admin" || userID == authorID
}
func getMyTasks(w http.ResponseWriter, r *http.Request) {
	log.Println("--- Запрос в getMyTasks поступил! ---") // Добавь это
	userID := r.Header.Get("X-User-Id")
	if userID == "" {
		http.Error(w, "X-User-Id header is required", 400)
		return
	}

	tasks := []Task{}
	// Исправил запрос: добавил ORDER BY и приведение типа для userID
	err := db.Select(&tasks, "SELECT * FROM tasks WHERE assignee_id = $1 ORDER BY due_date ASC", userID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err != nil {
		log.Printf("Error fetching my tasks for user %s: %v", userID, err) // Это появится в консоли
		http.Error(w, "Internal Server Error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}
func updateProject(w http.ResponseWriter, r *http.Request) {
    // Разрешаем только админам и участникам (согласно ТЗ 5.1)
    _, ok := requireRole(w, r, "admin", "member")
    if !ok {
        return
    }

    params := mux.Vars(r)
    projectID := params["id"]

    var p struct {
        Name        string `json:"name"`
        Description string `json:"description"`
    }

    if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
        http.Error(w, "Некорректный JSON", 400)
        return
    }

    // Валидация: название не должно быть пустым
    if p.Name == "" {
        http.Error(w, "Название проекта обязательно", 400)
        return
    }

    // Обновляем в БД
    _, err := db.Exec("UPDATE projects SET name = $1, description = $2 WHERE id = $3", 
        p.Name, p.Description, projectID)
    
    if err != nil {
        http.Error(w, "Ошибка обновления: "+err.Error(), 500)
        return
    }

    w.WriteHeader(http.StatusOK)
}
func updateComment(w http.ResponseWriter, r *http.Request) {
    // Получаем ID пользователя из заголовка (как во всем проекте)
    userID := r.Header.Get("X-User-Id")
    userRole := r.Header.Get("X-User-Role") // Убедись, что роль передается в хедерах или берется из БД

    params := mux.Vars(r)
    commentID := params["id"]

    var req struct {
        Text string `json:"text"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Ошибка данных", 400)
        return
    }

    // 1. Сначала проверяем, существует ли комментарий и кто его автор
    var authorID string
    err := db.QueryRow("SELECT user_id FROM comments WHERE id = $1", commentID).Scan(&authorID)
    if err != nil {
        http.Error(w, "Комментарий не найден", 404)
        return
    }

    // 2. Проверка прав: редактировать может только автор или админ
    if authorID != userID && userRole != "admin" {
        http.Error(w, "У вас нет прав на редактирование этого комментария", 403)
        return
    }

    // 3. Обновляем текст
    _, err = db.Exec("UPDATE comments SET text = $1 WHERE id = $2", req.Text, commentID)
    if err != nil {
        http.Error(w, "Ошибка БД", 500)
        return
    }

    w.WriteHeader(http.StatusOK)
}