package main

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

//Spin up two containerised webservers. Query one, and it will query another

func main() {
	router := gin.Default()
	router.GET("/hello", func(c *gin.Context) {
		resp, err := http.Get("http://service-a:8080/hello2")
		if err != nil {
			// This handles network issues (DNS failure, connection refused, timeout)
			log.Fatalf("Network Error: %v\n", err)
		}
		defer resp.Body.Close()

		// Check if the server returned an error code (404, 500, etc.)
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			log.Printf("Server returned error status: %d\n", resp.StatusCode)
			log.Printf("Server error message: %s\n", string(body))
			return
		}

		log.Println("Succesfully retrieved response")

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatalln(err)
		}

		fmt.Println(string(body))
		c.JSON(200, string(body))

	})
	router.GET("/hello3", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "hello3",
		})
	})
	router.Run() // listens on 0.0.0.0:8080 by default
}

//FROM: https://gin-gonic.com/en/docs/quickstart/
//FROM: https://medium.com/@foluwadaniel_8570/building-a-simple-web-server-with-docker-a-step-by-step-guide-a829d79e9a6c
