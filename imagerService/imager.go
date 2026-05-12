package main

import (
	"github.com/gin-gonic/gin"
)

//Spin up two containerised webservers. Query one, and it will query another

func main() {
	router := gin.Default()
	router.GET("/hello2", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "hello",
		})
	})
	router.Run() // listens on 0.0.0.0:8080 by default
}

//FROM: https://gin-gonic.com/en/docs/quickstart/
//FROM: https://medium.com/@foluwadaniel_8570/building-a-simple-web-server-with-docker-a-step-by-step-guide-a829d79e9a6c
