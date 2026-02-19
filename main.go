package main

	import (
		"fmt"
		"todoApps/types"

		"github.com/gin-gonic/gin"
		"todoApps/connect"
	)


	func index(c *gin.Context) {
		var todos []types.Todo
		
		// Mengambil semua data todo dari database
		result := connect.DB.Find(&todos)
		if result.Error != nil {
			c.JSON(500, gin.H{
				"error": result.Error.Error(),
			})
			return
		}

		c.JSON(200, gin.H{
			"message": "Data todo berhasil diambil",
			"data": todos,
		})
	}


func main() {
	connect.ConnectDatabase()

	r := gin.Default()

	r.GET("/todo", index)

	r.Run(":8080")
	fmt.Println("Hello, World! testst")
}