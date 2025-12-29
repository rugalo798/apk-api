package model

import "gorm.io/gorm"

type Apk struct {
	gorm.Model
	Name        string `json:"name"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url"`
	DownloadURL string `json:"download_url"`
	Version     string `json:"version"`
}
