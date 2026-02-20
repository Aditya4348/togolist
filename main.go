package main

	import (
		"fmt"
		"todoApps/types"

		"github.com/gin-gonic/gin"
		"todoApps/connect"
	)


	// fungsi Untuk mengmabil semua data yang ada di database
	func index(c *gin.Context) {
		search := c.Query("search") // Ambil nilai query parameter "search"
		isCompleted := c.Query("is_completed") // Ambil nilai query parameter "is_completed"
		
		var todos []types.Todo
		result := connect.DB.Model(&types.Todo{})

		// Jika query parameter "title" tidak kosong, tambahkan kondisi pencarian berdasarkan judul
		if search != ""{
			result = result.Where("task_name LIKE ?", "%"+search+"%")
		}
		
		// Jika query parameter "is_completed" tidak kosong, tambahkan kondisi pencarian berdasarkan status selesai
		if isCompleted != "" {
			result = result.Where("is_completed = ?", isCompleted == "true")
		}
		

		if err := result.Find(&todos).Error; err != nil {
			c.JSON(500, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(200, gin.H{
			"message": "Data todo berhasil diambil",
			"data": todos,
		})
	}

	func show(c *gin.Context) {
		id := c.Param("id")

		var todo types.Todo
		if err := connect.DB.Where("id = ?", id).First(&todo).Error; err != nil {
			c.JSON(404, gin.H{
				"error": "Todo tidak ditemukan",
			})
			return
		}

		c.JSON(200, gin.H{
			"message": "Data detail todo berhasil diambil",
			"data": todo,
		})
	}

	func create(c *gin.Context) {
		var input types.Todo

		if err := c.ShouldBindBodyWithJSON(&input); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		resultTodo := types.Todo{
			Title: input.Title,
			Description: input.Description,
			Date: input.Date,
		}

		if err := connect.DB.Create(&resultTodo).Error; err != nil {
			c.JSON(500, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(201, gin.H{
			"message": "Data todo berhasil dibuat",
			"data": resultTodo,
		})
	}

	func delete(c *gin.Context) {
		id := c.Param("id")

		var todo types.Todo
		if err := connect.DB.Where("id = ?", id).First(&todo).Error; err != nil {
			c.JSON(404, gin.H{
				"error": "Todo tidak ditemukan",
			})
			return
		}

		if err := connect.DB.Delete(&todo).Error; err != nil {
			c.JSON(500, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(200, gin.H{
			"message": "Data todo berhasil dihapus",
		})
	}
	


func main() {
	connect.ConnectDatabase()

	r := gin.Default()

	r.GET("/todo", index)
	r.GET("/todo/:id", show)
	r.DELETE("/todo/:id", delete)
	r.POST("/todo", create)
	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "Welcome to the Todo App!",
		})
	})


	r.Run(":8080")
	fmt.Println("Hello, World! testst")
}