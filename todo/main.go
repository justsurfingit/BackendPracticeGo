package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"todoapp/dbutils"
	"todoapp/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	dbName     = "todo"
	addr       = ":8080"
	reqTimeout = 5 * time.Second
)

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*") // or "*"
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func main() {
	// Connect to collections. For simplicity, we call Connect twice; ideally, reuse one client.
	rootCtx := context.Background()
	todoCol := dbutils.Connect(rootCtx, dbName, "todos")
	userCol := dbutils.Connect(rootCtx, dbName, "users")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.Handle("/todos", todosHandler(todoCol))
	mux.Handle("/users", usersHandler(userCol))
	mux.Handle("/auth", authHandler(userCol))

	log.Printf("listening on %s\n", addr)
	if err := http.ListenAndServe(addr, cors(mux)); err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

// todo handler - create list and update
func authHandler(col *mongo.Collection) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			type userAuth struct {
				UserName string `json:"userName"`
				Password string `json:"password"`
			}
			var req userAuth
			// decoding the json into struct as go can't identify json
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), reqTimeout)
			defer cancel()
			userid, err := dbutils.UserAuth(ctx, col, req.UserName, req.Password)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"userId": userid.Hex()})

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func todosHandler(col *mongo.Collection) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleListTodos(w, r, col)
		case http.MethodPost:
			handleCreateTodo(w, r, col)
		case http.MethodPatch:
			handleUpdateTodo(w, r, col)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

// updating todo
func handleUpdateTodo(w http.ResponseWriter, r *http.Request, col *mongo.Collection) {
	type updateReq struct {
		TodoID string `json:"todoId"`
		Done   bool   `json:"done"`
		Task   string `json:"task"`
	}
	var req updateReq
	// it is considering this schema and use schema ka hona chahiye
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	todoId, err := primitive.ObjectIDFromHex(req.TodoID)
	ctx, cancel := context.WithTimeout(r.Context(), reqTimeout)
	defer cancel()
	if err != nil {
		http.Error(w, "invalid todoId", http.StatusBadRequest)
		return
	}
	dbutils.UpdateTodoById(ctx, col, todoId, req.Task, req.Done)
	writeJSON(w, http.StatusOK, map[string]string{
		"Message": "Todo updated succesfully",
	})
}

// creating todo
func handleCreateTodo(w http.ResponseWriter, r *http.Request, col *mongo.Collection) {
	type createReq struct {
		Task   string `json:"task"`
		UserID string `json:"userId"`
	}
	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	userOID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		http.Error(w, "invalid userId", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), reqTimeout)
	defer cancel()

	oid, err := dbutils.CreateTodo(ctx, col, req.Task, userOID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"todoId": oid.Hex()})
}

func handleListTodos(w http.ResponseWriter, r *http.Request, col *mongo.Collection) {
	userIDHex := r.URL.Query().Get("userId")
	if userIDHex == "" {
		http.Error(w, "userId query parameter is required", http.StatusBadRequest)
		return
	}
	userOID, err := primitive.ObjectIDFromHex(userIDHex)
	if err != nil {
		http.Error(w, "invalid userId", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), reqTimeout)
	defer cancel()

	todos, err := dbutils.GetTodosByUserId(ctx, col, userOID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, todos)
}

// creating user
func usersHandler(col *mongo.Collection) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		type createReq struct {
			UserName string `json:"userName"`
			Password string `json:"password"`
		}
		var req createReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), reqTimeout)
		defer cancel()
		user := models.User{
			UserName: req.UserName,
			Password: req.Password,
		}
		oid, err := dbutils.CreateUser(ctx, col, user)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"userId": oid.Hex()})
	})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
