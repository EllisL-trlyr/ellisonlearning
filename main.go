package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("*.html")
	router.GET("/hello", func(c *gin.Context) {
		c.HTML(http.StatusOK, "hello.html", nil)
	})
	router.Run() // listens on 0.0.0.0:8080 by default
}

//FROM: https://gin-gonic.com/en/docs/quickstart/
//FROM: https://medium.com/@foluwadaniel_8570/building-a-simple-web-server-with-docker-a-step-by-step-guide-a829d79e9a6c
