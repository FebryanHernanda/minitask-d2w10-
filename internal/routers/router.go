package routers

import (
	"github.com/FebryanHernanda/minitask-d2w10/internal/handlers"
	"github.com/FebryanHernanda/minitask-d2w10/internal/repositories"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *pgxpool.Pool) *gin.Engine {
	r := gin.Default()

	productRepo := repositories.NewProductRepository(db)
	productHandler := handlers.NewProductHandler(productRepo)

	product := r.Group("/products")
	product.PATCH("/:id", productHandler.PatchProduct)

	return r
}
