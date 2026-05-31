package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// User описывает структуру данных пользователя.
// Теги `json:"..."` указывают, как поля будут называться в JSON-ответе.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Хранилище в памяти.
// map[int]User: ключ = ID, значение = объект User.
var (
	users  = make(map[int]User)
	mu     sync.RWMutex // Мьютекс для безопасной работы из нескольких горутин
	nextID = 1          // Счётчик для генерации уникальных ID
)

// writeJSON вспомогательная функция для отправки JSON-ответов.
// Избегает дублирования кода в каждом обработчике.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// handleUsers обрабатывает запросы к /users
func handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Читаем данные: блокируем только для чтения (RLock)
		mu.RLock()
		result := make([]User, 0, len(users))
		for _, u := range users {
			result = append(result, u)
		}
		mu.RUnlock()
		writeJSON(w, http.StatusOK, result)

	case http.MethodPost:
		defer r.Body.Close() // Обязательно закрываем тело запроса
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный формат JSON"})
			return
		}
		// Записываем данные: полная блокировка (Lock)
		mu.Lock()
		u.ID = nextID
		nextID++
		users[u.ID] = u
		mu.Unlock()
		writeJSON(w, http.StatusCreated, u)

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "метод не поддерживается"})
	}
}

// handleUserByID обрабатывает запросы к /users/{id}
func handleUserByID(w http.ResponseWriter, r *http.Request) {
	// Извлекаем ID из URL. Пример: "/users/5" -> "5"
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	if idStr == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "требуется ID пользователя"})
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID должен быть числом"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		mu.RLock()
		u, exists := users[id]
		mu.RUnlock()
		if !exists {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "пользователь не найден"})
			return
		}
		writeJSON(w, http.StatusOK, u)

	case http.MethodPut:
		defer r.Body.Close()
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный формат JSON"})
			return
		}
		mu.Lock()
		if _, exists := users[id]; !exists {
			mu.Unlock()
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "пользователь не найден"})
			return
		}
		u.ID = id // Сохраняем оригинальный ID, даже если клиент прислал другой
		users[id] = u
		mu.Unlock()
		writeJSON(w, http.StatusOK, u)

	case http.MethodDelete:
		mu.Lock()
		if _, exists := users[id]; !exists {
			mu.Unlock()
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "пользователь не найден"})
			return
		}
		delete(users, id)
		mu.Unlock()
		writeJSON(w, http.StatusNoContent, nil)

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "метод не поддерживается"})
	}
}

func main() {
	// Регистрация маршрутов
	// Примечание: в Go 1.22+ появилась нативная поддержка паттернов /users/{id},
	// но здесь используется ручной парсинг для понимания работы "под капотом".
	http.HandleFunc("/users/", handleUserByID)
	http.HandleFunc("/users", handleUsers)

	log.Println("🚀 Сервер запущен на http://localhost:8080")
	log.Println("Эндпоинты:")
	log.Println("  GET    /users       - список всех")
	log.Println("  POST   /users       - создать")
	log.Println("  GET    /users/{id}  - получить по ID")
	log.Println("  PUT    /users/{id}  - обновить")
	log.Println("  DELETE /users/{id}  - удалить")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("❌ Ошибка запуска сервера: %v", err)
	}
}