package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var port string
var server *http.Server
var router *http.ServeMux
var now time.Time
var err error
var response ApiResponse
var jsonData []byte
var method string
var path string
var idStr string
var id int
var user *User
var userIndex int
var found bool
var i int
var updatedUser User

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type ApiResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// TODO: in-memory storage, will be replaced later
var users []User
var nextID int

func initData() {
	now = time.Now()
	nextID = 1

	// some dummy data
	users = []User{
		{
			ID:        nextID,
			Name:      "John Doe",
			Email:     "John@Doe.com",
			CreatedAt: now,
		},
	}
	nextID++
}

func handleHealth(rWriter http.ResponseWriter, req *http.Request) {
	response = ApiResponse{
		Success: true,
		Data: map[string]interface{}{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
			"service":   "LegoManagerBackend",
		},
	}

	rWriter.Header().Set("Content-Type", "application/json")

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func handleUsers(rWriter http.ResponseWriter, req *http.Request) {
	method = req.Method

	switch method {
	case "GET":
		getAllUsers(rWriter, req)
	case "POST":
		createUser(rWriter, req)
	default:
		handleMethodNotAllowed(rWriter, req)
	}
}

func handleUserByID(rWriter http.ResponseWriter, req *http.Request) {
	path = req.URL.Path
	method = req.Method

	// Extract ID from path like /api/users/1
	idStr = strings.TrimPrefix(path, "/api/users/")
	if idStr == "" {
		handleNotFound(rWriter, req)
		return
	}

	id, err = strconv.Atoi(idStr)
	if err != nil {
		handleBadRequest(rWriter, req, "Invalid user ID")
		return
	}

	switch method {
	case "GET":
		getUserByID(rWriter, req, id)
	case "PUT":
		updateUser(rWriter, req, id)
	case "DELETE":
		deleteUser(rWriter, req, id)
	default:
		handleMethodNotAllowed(rWriter, req)
	}
}

func getAllUsers(rWriter http.ResponseWriter, req *http.Request) {
	response = ApiResponse{
		Success: true,
		Data: map[string]interface{}{
			"users": users,
			"count": len(users),
		},
	}

	rWriter.Header().Set("Content-Type", "application/json")

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func getUserByID(rWriter http.ResponseWriter, req *http.Request, id int) {
	user = findUserByID(id)
	if user == nil {
		handleNotFound(rWriter, req)
		return
	}

	response = ApiResponse{
		Success: true,
		Data:    user,
	}

	rWriter.Header().Set("Content-Type", "application/json")

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func createUser(rWriter http.ResponseWriter, req *http.Request) {
	var newUser User

	err = json.NewDecoder(req.Body).Decode(&newUser)
	if err != nil {
		handleBadRequest(rWriter, req, "Invalid JSON")
		return
	}

	err = validateUser(&newUser)
	if err != nil {
		handleBadRequest(rWriter, req, err.Error())
		return
	}

	now = time.Now()
	newUser.ID = nextID
	newUser.CreatedAt = now
	nextID++

	users = append(users, newUser)

	response = ApiResponse{
		Success: true,
		Data:    newUser,
	}

	rWriter.Header().Set("Content-Type", "application/json")
	rWriter.WriteHeader(http.StatusCreated)

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func updateUser(rWriter http.ResponseWriter, req *http.Request, id int) {
	userIndex = -1
	found = false

	for i, currentUser := range users {
		if currentUser.ID == id {
			userIndex = i
			found = true
			break
		}
	}

	if !found {
		handleNotFound(rWriter, req)
		return
	}

	err = json.NewDecoder(req.Body).Decode(&updatedUser)
	if err != nil {
		handleBadRequest(rWriter, req, "Invalid JSON")
		return
	}

	err = validateUser(&updatedUser)
	if err != nil {
		handleBadRequest(rWriter, req, err.Error())
		return
	}

	// keep orig id and creation date
	updatedUser.ID = id
	updatedUser.CreatedAt = users[userIndex].CreatedAt

	// update user in storage
	users[userIndex] = updatedUser

	response = ApiResponse{
		Success: true,
		Data:    updatedUser,
	}

	rWriter.Header().Set("Content-Type", "application/json")

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func deleteUser(rWriter http.ResponseWriter, req *http.Request, id int) {
	// find user index
	userIndex = -1
	found = false

	for i, currentUser := range users {
		if currentUser.ID == id {
			userIndex = i
			found = true
			break
		}
	}

	if !found {
		handleNotFound(rWriter, req)
		return
	}

	// Remove user from slice
	users = append(users[:userIndex], users[userIndex+1:]...)

	response = ApiResponse{
		Success: true,
		Data:    map[string]string{"message": "User deleted successfully"},
	}

	rWriter.Header().Set("Content-Type", "application/json")

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func findUserByID(id int) *User {
	for _, currentUser := range users {
		if currentUser.ID == id {
			return &currentUser
		}
	}
	return nil
}

func validateUser(user *User) error {
	var name string
	var email string

	name = strings.TrimSpace(user.Name)
	email = strings.TrimSpace(user.Email)

	if name == "" {
		return fmt.Errorf("name is required")
	}

	if email == "" {
		return fmt.Errorf("email is required")
	}

	if !strings.Contains(email, "@") {
		return fmt.Errorf("invalid email format")
	}

	// update trimmed values
	user.Name = name
	user.Email = email

	return nil
}

// Error handlers
func handleNotFound(rWriter http.ResponseWriter, req *http.Request) {
	response = ApiResponse{
		Success: false,
		Error:   "Resource not found",
	}

	rWriter.Header().Set("Content-Type", "application/json")
	rWriter.WriteHeader(http.StatusNotFound)

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func handleBadRequest(rWriter http.ResponseWriter, req *http.Request, message string) {
	response = ApiResponse{
		Success: false,
		Error:   message,
	}

	rWriter.Header().Set("Content-Type", "application/json")
	rWriter.WriteHeader(http.StatusBadRequest)

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func handleMethodNotAllowed(rWriter http.ResponseWriter, req *http.Request) {
	response = ApiResponse{
		Success: false,
		Error:   "Method not allowed",
	}

	rWriter.Header().Set("Content-Type", "application/json")
	rWriter.WriteHeader(http.StatusMethodNotAllowed)

	jsonData, err = json.Marshal(response)
	if err != nil {
		http.Error(rWriter, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	rWriter.Write(jsonData)
}

func setupRoutes() {
	// health check route
	router.HandleFunc("/health", handleHealth)

	// Users API
	router.HandleFunc("/api/users", handleUsers)
	router.HandleFunc("/api/users/", handleUserByID)
}

func main() {
	port = os.Getenv("PORT")
	if port == "" {
		port = "1234"
	}

	// init data
	initData()

	router = http.NewServeMux()
	setupRoutes()

	// Create Server
	server = &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	log.Printf("Server starting on port %s", port)
	err = server.ListenAndServe()
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
