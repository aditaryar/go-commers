package handlers

import (
	"go-commers/models"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
)

// ListProductCategories godoc
// @Summary      Ambil semua kategori produk
// @Tags         product-categories
// @Produce      json
// @Success      200  {array}  models.ProductCategory
// @Router       /product-categories [get]
func ListProductCategories(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var categories []models.ProductCategory
		db.Find(&categories)
		c.JSON(200, categories)
	}
}

// GetProductCategory godoc
// @Summary      Ambil detail kategori produk
// @Tags         product-categories
// @Produce      json
// @Param        id   path      int  true  "ID Kategori"
// @Success      200  {object}  models.ProductCategory
// @Failure      404  {object}  map[string]string
// @Router       /product-categories/{id} [get]
func GetProductCategory(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var category models.ProductCategory
		if err := db.First(&category, id).Error; err != nil {
			c.JSON(404, gin.H{"message": "Category not found"})
			return
		}
		c.JSON(200, category)
	}
}

// CreateProductCategory godoc
// @Summary      Buat kategori produk baru
// @Tags         product-categories
// @Accept       json
// @Produce      json
// @Param        category  body      models.ProductCategory  true  "Data Kategori"
// @Success      201       {object}  models.ProductCategory
// @Failure      400       {object}  map[string]string
// @Router       /product-categories [post]
func CreateProductCategory(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input models.ProductCategory
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"message": "Invalid input"})
			return
		}

		if input.Name == "" {
			c.JSON(400, gin.H{"message": "Name is required"})
			return
		}

		db.Create(&input)
		c.JSON(201, input)
	}
}

// UpdateProductCategory godoc
// @Summary      Update kategori produk
// @Tags         product-categories
// @Accept       json
// @Produce      json
// @Param        id        path      int                     true  "ID Kategori"
// @Param        category  body      models.ProductCategory  true  "Data Kategori Baru"
// @Success      200       {object}  models.ProductCategory
// @Failure      400       {object}  map[string]string
// @Failure      404       {object}  map[string]string
// @Router       /product-categories/{id} [put]
func UpdateProductCategory(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var category models.ProductCategory
		if err := db.First(&category, id).Error; err != nil {
			c.JSON(404, gin.H{"message": "Category not found"})
			return
		}

		var input models.ProductCategory
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"message": "Invalid input"})
			return
		}

		db.Model(&category).Updates(input)
		c.JSON(200, category)
	}
}

// DeleteProductCategory godoc
// @Summary      Hapus kategori produk
// @Tags         product-categories
// @Produce      json
// @Param        id   path      int  true  "ID Kategori"
// @Success      200  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /product-categories/{id} [delete]
func DeleteProductCategory(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var category models.ProductCategory
		if err := db.First(&category, id).Error; err != nil {
			c.JSON(404, gin.H{"message": "Category not found"})
			return
		}

		db.Delete(&category)
		c.JSON(200, gin.H{"message": "Category deleted"})
	}
}
