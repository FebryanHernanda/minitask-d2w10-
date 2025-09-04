package handlers

import (
	"net/http"
	"strconv"

	"github.com/FebryanHernanda/minitask-d2w10/internal/models"
	"github.com/FebryanHernanda/minitask-d2w10/internal/repositories"
	"github.com/FebryanHernanda/minitask-d2w10/internal/utils"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	repo *repositories.ProductRepository
}

func NewProductHandler(repo *repositories.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

func (h *ProductHandler) PatchProduct(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	var body models.Product
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid input",
			"success": false,
		})
		return
	}

	if body.Name != nil {
		if err := utils.ValidateProductName(*body.Name); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
				"success": false,
			})
			return
		}
	}

	if body.Price != nil {
		if err := utils.ValidateProductPrice(*body.Price); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
				"success": false,
			})
			return
		}
	}

	updated, err := h.repo.PatchProduct(c.Request.Context(), id, body)
	if err != nil {
		if err.Error() == "product not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Product not found",
				"success": false,
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Server error",
				"success": false,
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product updated",
		"success": true,
		"data":    updated,
	})
}
