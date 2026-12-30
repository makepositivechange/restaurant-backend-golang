package controllers

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetOrderItems(ctx *gin.Context) {

}

func GetOrderItem(ctx *gin.Context) {

}

func GetOrderItemsByOrder(ctx *gin.Context) {

}

func CreateOrderItems(ctx *gin.Context) {

}

func UpdateOrderItems(ctx *gin.Context) {

}

func ItemsByOrder(id string) (OrderItems []primitive.M, err error) {
	return OrderItems, nil
}
