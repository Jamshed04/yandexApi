package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/net/context"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"github.com/Jamshed04/yandexApi/config"
	"github.com/Jamshed04/yandexApi/yadisk"
	"time"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	cfg := config.Load()

	token := os.Getenv("YA_ACCESS_TOKEN")
	if token == "" {
		log.Fatal("YA_ACCESS_TOKEN is required")
	}

	client := yadisk.NewClient(token)

	router := gin.Default()

	router.GET("/api/ya/info", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		diskInfo, err := client.Disk.Get(ctx)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, diskInfo)
	})

	router.POST("/api/ya/upload", func(c *gin.Context) {
		filename := c.DefaultPostForm("filename", "")
		diskDir := c.DefaultPostForm("disk_dir", "/")
		overwrite := c.DefaultPostForm("overwrite", "false")

		if filename == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'filename' is required"})
			return
		}

		localPath := filepath.Join("image", filename)
		if fi, err := os.Stat(localPath); err != nil || fi.IsDir() {
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Local file not found: %s", localPath)})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "Provided filename is a directory, not a file"})
			return
		}

		overwriteBool := overwrite == "true"

		diskPath := path.Join(diskDir, filename)

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Minute)
		defer cancel()

		resp, err := client.Resources.UploadLocalFile(ctx, localPath, diskPath, overwriteBool)
		if err != nil {
			if resp != nil && resp.Body != nil {
				resp.Body.Close()
			}
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		if resp != nil && resp.Body != nil {
			defer resp.Body.Close()
		}

		c.JSON(http.StatusCreated, gin.H{
			"message":     "File uploaded successfully",
			"status":      resp.Status,
			"uploaded_to": diskPath,
		})
	})

	router.GET("/api/ya/download", func(c *gin.Context) {
		filename := c.DefaultQuery("filename", "")
		diskDir := c.DefaultQuery("disk_dir", "/")

		if filename == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'filename' is required"})
			return
		}

		diskPath := filepath.Join(diskDir, filename)
		localPath := filepath.Join("downloads", filename)

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Minute)
		defer cancel()

		if err := client.Resources.DownloadFile(ctx, diskPath, localPath); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":    "File downloaded successfully",
			"saved_to":   localPath,
			"downloaded": diskPath,
		})
	})

	router.GET("/api/ya/download/direct", func(c *gin.Context) {
		filename := c.DefaultQuery("filename", "")
		diskDir := c.DefaultQuery("disk_dir", "/")

		if filename == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'filename' is required"})
			return
		}

		diskPath := filepath.Join(diskDir, filename)

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Minute)
		defer cancel()

		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
		c.Header("Content-Type", "application/octet-stream")

		err := client.Resources.DownloadToWriter(ctx, diskPath, c.Writer)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
	})

	router.POST("/api/ya/publish", func(c *gin.Context) {
		pathParam := c.DefaultPostForm("path", "")
		if pathParam == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "path is required"})
			return
		}

		diskPath := path.Join("/", pathParam)

		ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		url, err := client.Resources.Publish(ctx, diskPath)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":    "Published",
			"public_url": url,
		})
	})

	router.POST("/api/ya/public-url", func(c *gin.Context) {
		path := c.DefaultPostForm("path", "")
		if path == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "path is required"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		url, err := client.Resources.GetPublicURL(ctx, path)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"public_url": url,
		})
	})

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Error starting server: %s", err)
	}

}
