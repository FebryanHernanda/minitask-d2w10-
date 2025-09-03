package handlers

import (
	"net/http"
	"strconv"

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

	var body map[string]interface{}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid input",
			"success": false,
		})
		return
	}

	if name, ok := body["name"].(string); ok {
		if err := utils.ValidateProductName(name); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
				"success": false,
			})
			return
		}
	}

	if price, ok := body["price"].(float64); ok {
		if err := utils.ValidateProductPrice(int(price)); err != nil {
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
