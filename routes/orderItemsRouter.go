package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/makepositivechange/restaurant-project-go/controllers"
)

func OrderItemRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/orderItems", controllers.GetOrderItems)
	incomingRoutes.GET("/orderItems/:orderItem_id", controllers.GetOrderItem)
	incomingRoutes.POST("/orderItems", controllers.CreateOrderItems)
	incomingRoutes.PATCH("/orderItems/:orderItem_id", controllers.UpdateOrderItems)
	incomingRoutes.GET("/orderItems-order/:order_id", controllers.GetOrderItemsByOrder)
}
