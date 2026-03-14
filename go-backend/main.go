package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default() // Logger + Recover ミドルウェア込み

    api := r.Group("/api/v1")
    {
        api.GET("/users", func(c *gin.Context) {
            c.JSON(http.StatusOK, gin.H{"users": []string{"Alice", "Bob"}})
        })
        api.POST("/users", func(c *gin.Context) {
            var body struct {
                Name string `json:"name"`
            }
            if err := c.ShouldBindJSON(&body); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
                return
            }
            c.JSON(http.StatusCreated, gin.H{"name": body.Name})
        })
    }

    r.Run(":8080")
}