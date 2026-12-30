package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Orderitem struct {
	ID          primitive.ObjectID `bson:"_id"`
	Quantity    *string            `json:"quantity" validate:"required, eq=S|eq=M|eq=L"`
	UnitPrice   *float64           `json:"unit_price" validate:"required"`
	Created_At  time.Time          `json:"created_at"`
	Updated_At  time.Time          `json:"updated_at"`
	FoodID      *string            `json:"food_id" validate:"required"`
	OrderItemID string             `json:"order_item_id"`
	OrderID     string             `json:"order_id" validate:"required"`
}
