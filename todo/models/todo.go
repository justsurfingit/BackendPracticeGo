package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// todo Schema
type Todo struct {
	TodoId    primitive.ObjectID `json:"todoId" bson:"_id,omitempty"`
	UserId    primitive.ObjectID `json:"userId" bson:"userId"`
	Task      string             `json:"task" bson:"task"`
	Done      bool               `json:"done" bson:"done"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
}
