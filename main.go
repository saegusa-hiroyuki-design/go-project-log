package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// HTMLを読み込む設定
	r.LoadHTMLGlob("templates/*")

	// メイン画面
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"User": "ひろ",
		})
	})

	r.Run(":8080")
}
