package urlshorthener

import (
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
)

// URL storage
var urlStore = make(map[string]string)

func GenerateShortKey() string {
	// create a charset
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// WARN: deprecated
	// FIX:  fix it with new version
	// INFO: GO 1.20 automatically fixes this issue
	// rand.Seed(time.Now().UnixNano())

	shortKey := make([]byte, 6)
	for i := range shortKey {
		shortKey[i] = charset[rand.Intn(len(charset))]
		// shortKey[0] = G
		// shortKey[1] = C
		// shortKey[2] = c
		// ...
	}
	return string(shortKey)

}

func ExecuteURLShorthener() {

	// create a new web Engine with default values
	r := gin.Default()

	// HTTP GET Method with Method handler function
	r.GET("/shorten", func(ctx *gin.Context) {
		originalURL := ctx.Query("url") // gets url=http://www.example.com

		// if url="" is empty gives HTTP Error Status Code with BadRequest
		if originalURL == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "URL Parameter is missing",
			})
			return
		}

		// Generate shortkey for the given original url
		shortKey := GenerateShortKey()
		urlStore[shortKey] = originalURL // status_key : shortkey  MAP

		// adds to gin Context a JSON Response with HTTP Status OK Code and  with message
		ctx.JSON(http.StatusOK, gin.H{
			"short_key": shortKey,
		})
	})

	// redirect to the original URL
	r.GET("/:shortKey", func(ctx *gin.Context) {
		shortKey := ctx.Param("shortKey")
		originalURL, exists := urlStore[shortKey]

		// if exists is not true (false) then ...
		if !exists {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "Short URL not found",
			})
			return
		}

		ctx.Redirect(http.StatusMovedPermanently, originalURL)
	})

	// Runs on localhost:8080
	r.Run(":8080")
}

// WARN: use curl to give arguments

// TODO:
