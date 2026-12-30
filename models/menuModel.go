package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Menu struct {
	ID         primitive.ObjectID `bson:"_id"`
	Name       string             `json:"name" validate:"required"`
	Category   string             `json:"category"`
	StartDate  *time.Time         `json:"start_date"`
	EndDate    *time.Time         `json:"end_date"`
	Created_at time.Time          `json:"created_at"`
	Updated_At time.Time          `json:"updated_at"`
	Food_ID    string             `json:"food_id"`
	Menu_ID    *string            `json:"menu_id" validate:"required"`
}
