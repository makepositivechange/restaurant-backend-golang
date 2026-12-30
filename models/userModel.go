package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `bson:"_id"`
	First_Name   *string            `json:"first_name" validate:"required,min=2,max=100"`
	Last_Name    *string            `json:"last_name" validate:"required,min=2,max=100"`
	Password     *string            `json:"password" validate:"min=6"`
	Email        *string            `json:"email" validate:"email, required"`
	Avatar       *string            `json:"avatar"`
	Phone        *string            `json:"phone" validate:"required"`
	Token        *string            `json:"token"`
	RefreshToken *string            `json:"refresh_token"`
	UserID       string             `json:"user_id"`
	Created_At   time.Time          `json:"created_at"`
	Updated_At   time.Time          `json:"updated_at"`
}
