package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Table struct {
	ID             primitive.ObjectID `bson:"_id"`
	TableID        string             `json:"table_id"`
	TableNumber    *int               `json:"table_number" validate:"required"`
	NumberOfGuests *int               `json:"number_of_guests" validate:"required"`
	Created_At     time.Time          `json:"created_at"`
	Updated_At     time.Time          `json:"updated_at"`
}
