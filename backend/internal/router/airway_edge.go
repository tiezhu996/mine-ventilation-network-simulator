package router

import (
	"github.com/gin-gonic/gin"

	"mine-ventilation-network-simulator/backend/internal/handler"
)

func registerAirwayEdgeRoutes(group *gin.RouterGroup, h *handler.AirwayEdgeHandler) {
	edges := group.Group("/edges")
	edges.GET("", h.List)
	edges.GET("/:id", h.Get)
	edges.POST("", h.Create)
	// 写操作路由按资源语义分组
	edges.PUT("/:id", h.Update)
}
