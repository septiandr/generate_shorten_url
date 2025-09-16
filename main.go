package main

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Struct untuk menyimpan data URL
type URL struct {
	OriginalURL string `json:"original_url"`
	ShortCode   string `json:"short_code"`
	Clicks      int    `json:"clicks"`
}

// Penyimpanan sementara (in-memory)
var urlStore = make(map[string]*URL)

// Karakter untuk generate short code
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func init() {
	rand.Seed(time.Now().UnixNano())
}

// Generate kode pendek acak
func GenerateShortCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// Endpoint untuk membuat short URL
func ShortenURL(c *gin.Context) {
	var req struct {
		URL string `json:"url"`
	}

	if err := c.BindJSON(&req); err != nil || req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	code := GenerateShortCode(6)
	urlStore[code] = &URL{OriginalURL: req.URL, ShortCode: code, Clicks: 0}

	c.JSON(http.StatusOK, gin.H{
		"short_url": "http://localhost:8080/" + code,
	})
}

// Endpoint untuk redirect
func Redirect(c *gin.Context) {
	code := c.Param("code")
	if url, ok := urlStore[code]; ok {
		url.Clicks++
		c.Redirect(http.StatusFound, url.OriginalURL)
	} else {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
	}
}

// Endpoint untuk statistik
func Stats(c *gin.Context) {
	code := c.Param("code")
	if url, ok := urlStore[code]; ok {
		c.JSON(http.StatusOK, gin.H{
			"original_url": url.OriginalURL,
			"short_code":   url.ShortCode,
			"clicks":       url.Clicks,
		})
	} else {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
	}
}

func main() {
	r := gin.Default()

	r.POST("/shorten", ShortenURL)
	r.GET("/:code", Redirect)
	r.GET("/stats/:code", Stats)

	r.Run(":8080") // jalankan di port 8080
}
