package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type User struct {
	UserId   primitive.ObjectID `json:"userId" bson:"_id,omitempty"`
	UserName string             `json:"userName" bson:"userName"`
	Password string             `json:"password" bson:"password"`
}
