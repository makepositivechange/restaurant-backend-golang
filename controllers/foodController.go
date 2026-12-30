package controllers

import (
	"context"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/makepositivechange/restaurant-project-go/database"
	"github.com/makepositivechange/restaurant-project-go/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var foodCollection *mongo.Collection = database.OpenCollection(database.Client, "food")
var validate = validator.New()

func GetFoods(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	recordperPage, err := strconv.Atoi(ctx.Query("recordPerPage"))
	if err != nil || recordperPage < 1 {
		recordperPage = 10
	}

	page, err := strconv.Atoi(ctx.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}

	startIndex := (page - 1) * recordperPage
	startIndex, err = strconv.Atoi(ctx.Query("startIndex"))

	matchStage := bson.D{{Key: "$match", Value: bson.D{}}}
	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{{Key: "_id", Value: "null"}}},
			{Key: "total_count", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "data", Value: bson.D{{Key: "$push", Value: "$$ROOT"}}},
		}},
	}
	projectStage := bson.D{
		{
			Key: "$project", Value: bson.D{
				{Key: "_id", Value: 0},
				{Key: "total_count", Value: 1},
				{Key: "food_items", Value: bson.D{{Key: "$slice", Value: []interface{}{"$data", startIndex, recordperPage}}}},
			},
		},
	}

	cursor, err := foodCollection.Aggregate(requestCtx, mongo.Pipeline{
		matchStage, groupStage, projectStage,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while aggregating food items"})
	}

	var allFoods []bson.M
	err = cursor.All(requestCtx, &allFoods)
	if err != nil {
		log.Fatal(err)
	}
	ctx.JSON(http.StatusOK, allFoods[0])
}

func GetFood(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	foodID := ctx.Param("food_id")
	var food models.Food

	err := foodCollection.FindOne(requestCtx, bson.M{"food_id": foodID}).Decode(&food)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while fetch"})
		return
	}
	ctx.JSON(http.StatusOK, food)
}

func CreateFood(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	var menu models.Menu
	var food models.Food

	err := ctx.BindJSON(&food)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = validate.Struct(food)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = menuCollection.FindOne(requestCtx, bson.M{"menu_id": food.Menu_id}).Decode(&menu)
	if err != nil {
		msg := errors.New("menu was not found")
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
		return
	}

	food.Created_At, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
	food.Updated_At, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
	food.ID = primitive.NewObjectID()
	food.Food_id = food.ID.Hex()
	var num = toFixed(*food.Price, 2)
	food.Price = &num

	result, insertErr := foodCollection.InsertOne(ctx, food)
	if insertErr != nil {
		msg := errors.New("food item was not created")
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func UpdateFood(ctx *gin.Context) {
	requestCtx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	var menu models.Menu
	var food models.Food

	foodId := ctx.Param("food_id")
	err := ctx.BindJSON(&food)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var updateObj primitive.D

	if food.Name != nil {
		updateObj = append(updateObj, bson.E{Key: "name", Value: food.Name})
	}

	if food.Price != nil {
		updateObj = append(updateObj, bson.E{Key: "price", Value: food.Price})

	}

	if food.Food_image != nil {
		updateObj = append(updateObj, bson.E{Key: "food_image", Value: food.Food_image})
	}

	if food.Menu_id != nil {
		err := foodCollection.FindOne(requestCtx, bson.M{"menu_id": food.Menu_id}).Decode(&menu)
		if err != nil {
			msg := "message: Menu was not found"
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}

		updateObj = append(updateObj, bson.E{Key: "menu", Value: food.Price})
	}

	food.Updated_At, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
	updateObj = append(updateObj, bson.E{Key: "updated_at", Value: food.Updated_At})

	upsert := true
	filter := bson.M{"food_id": foodId}

	opt := options.UpdateOptions{
		Upsert: &upsert,
	}

	result, err := foodCollection.UpdateOne(requestCtx, filter, bson.D{{Key: "$set", Value: updateObj}}, &opt)
	if err != nil {
		msg := "food item failed to upsert"
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": msg})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func round(num float64) int {
	return int(num + math.Copysign(0.5, num))
}

func toFixed(num float64, precision int) float64 {
	output := math.Pow(10, float64(precision))
	return float64(round(num*output)) / output
}
