package models

// Mohe 魔盒通关英雄（由 hero 表同步）
type Mohe struct {
	ID      int    `json:"id" gorm:"primaryKey"`
	HeroID  int    `json:"heroId" gorm:"column:heroId;uniqueIndex"`
	Name    string `json:"name"`
	Img     string `json:"img"`
	HeroKey string `json:"heroKey" gorm:"column:heroKey;size:64;uniqueIndex"`
	Count   int    `json:"count" gorm:"column:count"`
}

func (Mohe) TableName() string { return "mohe" }

// MoheImg 魔盒通关阵容图
type MoheImg struct {
	ID      int    `json:"id" gorm:"primaryKey"`
	MoheID  int    `json:"moheId" gorm:"column:moheId;index"`
	HeroKey string `json:"heroKey" gorm:"column:heroKey;size:64;index"`
	Seq     int    `json:"seq"`
	Name    string `json:"name" gorm:"column:name;size:128"`
	File    string `json:"file"`
	Url     string `json:"url"`
}

func (MoheImg) TableName() string { return "mohe_img" }

// MoheImageView 前端展示用通关图
type MoheImageView struct {
	ID   int    `json:"id"`
	Seq  int    `json:"seq"`
	Name string `json:"name"`
	Url  string `json:"url"`
}

// MoheListItem 列表/详情返回
type MoheListItem struct {
	ID      int             `json:"id"`
	HeroID  int             `json:"heroId"`
	Name    string          `json:"name"`
	Img     string          `json:"img"`
	HeroKey string          `json:"heroKey"`
	Count   int             `json:"count"`
	Images  []MoheImageView `json:"images"`
}
