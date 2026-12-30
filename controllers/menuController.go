package controllers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/makepositivechange/restaurant-project-go/database"
	"github.com/makepositivechange/restaurant-project-go/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var menuCollection *mongo.Collection = database.OpenCollection(database.Client, "menu")

func GetMenus(ctx *gin.Context) {
	var requestCtx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	result, err := menuCollection.Find(requestCtx, bson.M{})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while listing the menu items"})
	}

	var allMenus []bson.M
	err = result.All(ctx, &allMenus)
	if err != nil {
		log.Fatal(err)
	}
	ctx.JSON(http.StatusOK, allMenus)

}

func GetMenu(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	menuId := ctx.Param("menu_id")
	var menu models.Menu

	err := menuCollection.FindOne(requestCtx, bson.M{"menu_id": menuId}).Decode(&menu)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error while fetching the menu"})
	}
	ctx.JSON(http.StatusOK, menu)
}

func CreateMenu(ctx *gin.Context) {
	var menu models.Menu
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	err := ctx.BindJSON(&menu)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = validate.Struct(menu)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	menu.Created_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
	menu.Updated_At, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
	menu.ID = primitive.NewObjectID()
	menuID := menu.ID.Hex()
	menu.Menu_ID = &menuID
	result, err := menuCollection.InsertOne(requestCtx, menu)
	if err != nil {
		msg := fmt.Sprintf("Menu item is not created:%v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
	}

	ctx.JSON(http.StatusOK, result)

}

func UpdateMenu(ctx *gin.Context) {
	var menu models.Menu
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	err := ctx.Bind(&menu)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	menuId := ctx.Param("menu_id")
	filter := bson.M{"menu_id": menuId}
	var updateObj primitive.D

	if menu.StartDate != nil && menu.EndDate != nil {
		if !inTimeSpan(*menu.StartDate, *menu.EndDate, time.Now()) {
			msg := "kindly retype the time"
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}

		updateObj = append(updateObj, bson.E{Key: "start_date", Value: menu.StartDate})
		updateObj = append(updateObj, bson.E{Key: "end_date", Value: menu.EndDate})

		if menu.Name != "" {
			updateObj = append(updateObj, bson.E{Key: "name", Value: menu.Name})
		}
		if menu.Category != "" {
			updateObj = append(updateObj, bson.E{Key: "name", Value: menu.Category})
		}
		menu.Updated_At, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		updateObj = append(updateObj, bson.E{Key: "updated_at", Value: menu.Updated_At})
		upsert := true

		opt := options.UpdateOptions{
			Upsert: &upsert,
		}

		result, err := menuCollection.UpdateOne(requestCtx, filter, bson.D{
			{Key: "$set", Value: updateObj},
		}, &opt)
		if err != nil {
			msg := "Menu update failed"
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
		}

		ctx.JSON(http.StatusOK, result)
	}
}

func inTimeSpan(start, end, check time.Time) bool {
	return start.After(time.Now()) && end.After(start)
}
