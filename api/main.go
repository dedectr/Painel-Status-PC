package main

import (
	"api/infra/cpus"
	"api/infra/disk"
	"api/infra/ram"
	"net/http"

	"github.com/gin-gonic/gin"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func main() {
	router := gin.Default()
	router.Use(corsMiddleware())
	router.GET("/cpu", func(c *gin.Context) {
		cores := cpus.CpuPerCore()
		total := 0.0
		if len(cores) > 0 {
			soma := 0.0
			for _, v := range cores {
				soma += v
			}
			total = soma / float64(len(cores))
		}
		c.JSON(http.StatusOK, gin.H{
			"cpu":   total,
			"cores": cores,
		})
	})
	router.GET("/ram/TOTAL", func(c *gin.Context) {
		messagens := ram.RamInfoTotal()
		c.JSON(http.StatusOK, gin.H{
			"cpu": messagens,
		})
	})
	router.GET("/ram/USADA", func(c *gin.Context) {
		messagens := ram.RamInfoUsada()
		c.JSON(http.StatusOK, gin.H{
			"cpu": messagens,
		})
	})

	router.GET("/disk", func(c *gin.Context) {
		messagens := disk.DisckInfoTotalRaiz()
		c.JSON(http.StatusOK, gin.H{
			"cpu": messagens,
		})
	})
	router.Run()
}
