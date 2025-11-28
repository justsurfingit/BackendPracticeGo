package dbutils

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"todoapp/helper"
	"todoapp/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateUser(ctx context.Context, col *mongo.Collection, user models.User) (primitive.ObjectID, error) {
	name := strings.TrimSpace(user.UserName)
	password := strings.TrimSpace(user.Password)
	// check for name
	if name == "" {
		return primitive.NilObjectID, errors.New("User name is required")
	}
	if len(password) < 8 {
		return primitive.NilObjectID, errors.New("Password is too short. Must be atleast 8 characters long")
	}
	hashedPassword, err := helper.Encrypt(password)
	if err != nil {
		return primitive.NilObjectID, fmt.Errorf("hash password: %w", err)
	}

	newUser := user
	newUser.Password = hashedPassword
	if newUser.UserId == primitive.NilObjectID {
		newUser.UserId = primitive.NewObjectID()
	}

	res, err := col.InsertOne(ctx, newUser)
	if err != nil {
		return primitive.NilObjectID, fmt.Errorf("insert user: %w", err)
	}
	oid, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, fmt.Errorf("unexpected inserted ID type %T", res.InsertedID)
	}

	fmt.Println("Inserted user", oid.Hex())
	return oid, nil
}

func CreateTodo(ctx context.Context, col *mongo.Collection, task string, UserId primitive.ObjectID) (primitive.ObjectID, error) {
	task = strings.TrimSpace(task)
	if task == "" {
		return primitive.NilObjectID, errors.New("Task is required")
	}
	var neoTodo models.Todo
	neoTodo.Task = task
	neoTodo.UserId = UserId
	neoTodo.Done = false
	neoTodo.CreatedAt = time.Now()
	res, err := col.InsertOne(ctx, neoTodo)
	if err != nil {
		return primitive.NilObjectID, fmt.Errorf("insert todo: %w", err)
	}
	oid, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, fmt.Errorf("unexpected inserted ID type %T", res.InsertedID)
	}
	fmt.Println("Inserted todo", res)
	return oid, nil

}

func GetTodoById(ctx context.Context, col *mongo.Collection, todoId primitive.ObjectID) (models.Todo, error) {
	var t models.Todo
	err := col.FindOne(ctx, bson.M{"_id": todoId}).Decode(&t)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return models.Todo{}, fmt.Errorf("todo not found: %w", err)
		}
		return models.Todo{}, fmt.Errorf("find todo: %w", err)
	}
	return t, nil
}

func UpdateTodoById(ctx context.Context, col *mongo.Collection, todoId primitive.ObjectID, task string, done bool) (models.Todo, error) {
	curTodo, err := GetTodoById(ctx, col, todoId)
	if err != nil {
		return models.Todo{}, fmt.Errorf("Todo not found")
	}
	curTodo.Task = task
	curTodo.Done = done
	curTodo.CreatedAt = time.Now()
	res, err := col.UpdateOne(ctx, bson.M{"_id": todoId}, bson.M{"$set": curTodo})
	if err != nil {
		return models.Todo{}, fmt.Errorf("update todo: %w", err)
	}
	if res.MatchedCount == 0 {
		return models.Todo{}, fmt.Errorf("todo not found")
	}

	return curTodo, nil

}

func GetTodosByUserId(ctx context.Context, col *mongo.Collection, userId primitive.ObjectID) ([]models.Todo, error) {
	// we have to get all the todos for given userId
	var todos []models.Todo
	cur, err := col.Find(ctx, bson.M{"userId": userId})
	if err != nil {
		return nil, fmt.Errorf("find todos: %w", err)
	}
	// defer cur.Close(ctx)
	for cur.Next(ctx) {
		var t models.Todo
		if err := cur.Decode(&t); err != nil {
			return nil, fmt.Errorf("decode todo: %w", err)
		}
		todos = append(todos, t)
	}
	if err := cur.Err(); err != nil {
		return nil, fmt.Errorf("iterate todos: %w", err)
	}

	return todos, nil
}
func UserAuth(ctx context.Context, col *mongo.Collection, username string, password string) (primitive.ObjectID, error) {
	var user models.User
	err := col.FindOne(ctx, bson.M{"userName": username}).Decode(&user)
	if err != nil {
		return primitive.NilObjectID, fmt.Errorf("find user: %w", err)
	}

	// Compare stored hash with provided password (hash first, then candidate).
	if err := helper.Compare(user.Password, password); err != nil {
		return primitive.NilObjectID, fmt.Errorf("invalid credential: %w", err)
	}
	// user is correct and valid

	return user.UserId, nil
}
