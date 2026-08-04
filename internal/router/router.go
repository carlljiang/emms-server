package router

import (
	"github.com/emms-org/emms-server/internal/handler"
	"github.com/emms-org/emms-server/internal/middleware"
	jwtpkg "github.com/emms-org/emms-server/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func SetupRouter(
	jwtManager *jwtpkg.JWTManager,
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,
	orderHandler *handler.OrderHandler,
) *gin.Engine {
	r := gin.Default()

	// global middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "emms-server"})
	})

	// serve frontend static files
	r.Static("/css", "./frontend/css")
	r.Static("/js", "./frontend/js")
	r.Static("/assets", "./frontend/assets")
	r.GET("/", func(c *gin.Context) { c.File("./frontend/index.html") })

	api := r.Group("/api/v1")

	// ===== public routes =====

	// user auth
	api.POST("/user/register", userHandler.Register)
	api.POST("/user/login", userHandler.Login)

	// product (public read)
	api.GET("/product/categories", productHandler.ListCategories)
	api.GET("/product/brands", productHandler.ListBrands)
	api.GET("/product/spu/:id", productHandler.GetSPU)
	api.GET("/product/spu", productHandler.ListSPU)

	// ===== auth required =====
	auth := api.Group("")
	auth.Use(middleware.AuthMiddleware(jwtManager))

	// user profile
	auth.GET("/user/profile", userHandler.GetProfile)
	auth.PUT("/user/profile", userHandler.UpdateProfile)

	// cart
	auth.POST("/cart", orderHandler.AddToCart)
	auth.GET("/cart", orderHandler.GetCart)
	auth.PUT("/cart/:id", orderHandler.UpdateCart)
	auth.DELETE("/cart/:id", orderHandler.RemoveFromCart)

	// order
	auth.POST("/order", orderHandler.CreateOrder)
	auth.GET("/order", orderHandler.ListOrders)
	auth.GET("/order/:id", orderHandler.GetOrder)
	auth.PUT("/order/:id/cancel", orderHandler.CancelOrder)

	// ===== admin routes =====
	admin := auth.Group("")
	admin.Use(middleware.AdminMiddleware())

	// product management
	admin.POST("/product/category", productHandler.CreateCategory)
	admin.PUT("/product/category/:id", productHandler.UpdateCategory)
	admin.DELETE("/product/category/:id", productHandler.DeleteCategory)
	admin.POST("/product/brand", productHandler.CreateBrand)
	admin.POST("/product/spu", productHandler.CreateSPU)
	admin.PUT("/product/spu/:id", productHandler.UpdateSPU)
	admin.DELETE("/product/spu/:id", productHandler.DeleteSPU)
	admin.PUT("/product/spu/:id/status", productHandler.UpdateSPUStatus)
	admin.POST("/product/sku", productHandler.CreateSKU)
	admin.PUT("/product/sku/:id", productHandler.UpdateSKU)
	admin.DELETE("/product/sku/:id", productHandler.DeleteSKU)

	return r
}
