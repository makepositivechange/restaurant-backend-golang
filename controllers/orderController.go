package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/makepositivechange/restaurant-project-go/database"
	"github.com/makepositivechange/restaurant-project-go/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var orderCollection *mongo.Collection = database.OpenCollection(database.Client, "order")

func GetOrders(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	result, err := orderCollection.Find(requestCtx, bson.M{})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while listing order items"})
		return
	}

	var allOrders []bson.M
	err = result.All(requestCtx, &allOrders)
	if err != nil {
		log.Fatal(err)
	}

	ctx.JSON(http.StatusOK, allOrders[0])

}

func GetOrder(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	orderId := ctx.Param("order_id")
	var order models.Order

	err := orderCollection.FindOne(requestCtx, bson.M{"order_id": orderId}).Decode(&order)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, order)

}

func CreateOrder(ctx *gin.Context) {

}

func UpdateOrder(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	// var table models.Table
	var order models.Order

	var updateObj primitive.D

	menuId := ctx.Param("order_id")

	err := ctx.Bind(&order)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if order.TableID != nil {
		err := orderCollection.FindOne(requestCtx, bson.M{"order_id": order.OrderID}).Decode(&order)
		if err != nil {
			msg := "Menu not found"
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
		updateObj = append(updateObj, bson.E{Key: "menu", Value: menuId})
	}
}
