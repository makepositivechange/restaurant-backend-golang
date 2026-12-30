package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Invoice struct {
	ID             primitive.ObjectID `bson:"_id"`
	Invoice_ID     string             `json:"invoice_id"`
	Order_ID       string             `json:"order_id"`
	PaymentMethod  *string            `json:"payment_order" validate:"eq=CARD|eq=CASH|eq="`
	PaymentDueDate time.Time          `json:"payment_due_date"`
	Create_At      time.Time          `json:"created_at"`
	Updated_At     time.Time          `json:"updated_at"`
}
