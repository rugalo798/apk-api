package handler

import (
	"apk-api/internal/database"
	"apk-api/internal/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateApkRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url" binding:"required,url"`
	DownloadURL string `json:"download_url" binding:"required,url"`
	Version     string `json:"version"`
}

func CreateApk(c *gin.Context) {
	var req CreateApkRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	apk := model.Apk {
		Name: req.Name,
		Description: req.Description,
		IconURL: req.IconURL,
		DownloadURL: req.DownloadURL,
		Version: req.Version,		
	}

	if err := database.DB.Create(&apk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, apk)
}

func ListApks(c *gin.Context) {
	var apks []model.Apk

	if err := database.DB.Find(&apks).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, apks)
}

func GetApk(c *gin.Context) {
	var apk model.Apk

	if err := database.DB.First(&apk, c.Param("id")).Error; err != nil {
		c.JSON(404, gin.H{"error": "APK não encontrado"})
		return
	}

	c.JSON(200, apk)
}