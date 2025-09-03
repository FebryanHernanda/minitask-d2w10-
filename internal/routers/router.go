package routers

import (
	"github.com/FebryanHernanda/minitask-d2w10/internal/handlers"
	"github.com/FebryanHernanda/minitask-d2w10/internal/repositories"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	productRepo := repositories.NewProductRepository()
	productHandler := handlers.NewProductHandler(productRepo)

	product := r.Group("/products")
	{
		product.PATCH("/:id", productHandler.PatchProduct)
	}

	return r
}
