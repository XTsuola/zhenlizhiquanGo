package duel

import (
	my "go_project/config"
	"go_project/models"
)

type cardTpl struct {
	Cost   int
	Name   string
	Att    int
	Life   int
	Effect string
	Count  int
}

type factionMeta struct {
	ID   string
	Name string
	Tone string
	Desc string
	Data []cardTpl
}

// Faction 阵营和它的卡池
type Faction struct {
	ID    string            `json:"id"`
	Name  string            `json:"name"`
	Tone  string            `json:"tone"`
	Desc  string            `json:"desc"`
	Cards []models.DuelCard `json:"cards"`
}

var factions = []factionMeta{
	{
		ID: "renzu", Name: "人族", Tone: "#1a6fa5", Desc: "稳健平衡",
		Data: []cardTpl{
			{2, "士兵", 2, 2, "", 6},
			{2, "战士", 3, 1, "", 4},
			{3, "骑兵", 4, 4, "", 3},
			{4, "剑圣", 7, 2, "连击", 1},
			{4, "法师", 5, 3, "", 2},
			{5, "火炮", 5, 8, "", 2},
			{6, "城堡", 11, 11, "护甲1", 1},
			{8, "国王", 15, 15, "群体友军攻击+1，生命+1，获得践踏", 1},
		},
	},
	{
		ID: "mozu", Name: "魔族", Tone: "#c01b10", Desc: "高攻低血",
		Data: []cardTpl{
			{2, "魔兵", 3, 1, "", 6},
			{2, "魔爪", 4, 1, "", 4},
			{3, "魔骑", 5, 3, "", 3},
			{4, "魔刃", 8, 1, "践踏", 1},
			{4, "术士", 6, 2, "", 2},
			{5, "魔炮", 6, 7, "", 2},
			{6, "魔塔", 12, 10, "", 1},
			{8, "魔王", 16, 14, "群体友军攻击+5", 1},
		},
	},
}

func validFaction(id string) bool {
	for _, f := range factions {
		if f.ID == id {
			return true
		}
	}
	return false
}

func factionLabel(id string) string {
	for _, f := range factions {
		if f.ID == id {
			return f.Name
		}
	}
	return id
}

// Ensure 建表；卡池为空时写入种子，并同步模板中的效果字段
func Ensure() error {
	if my.DB == nil {
		return ErrDB
	}
	if err := my.DB.AutoMigrate(&models.DuelCard{}, &models.DuelRoom{}); err != nil {
		return dbErr(err)
	}
	var n int64
	if err := my.DB.Model(&models.DuelCard{}).Count(&n).Error; err != nil {
		return dbErr(err)
	}
	if n == 0 {
		rows := make([]models.DuelCard, 0, 16)
		for _, f := range factions {
			for _, c := range f.Data {
				rows = append(rows, models.DuelCard{
					Faction: f.ID,
					Cost:    c.Cost,
					Name:    c.Name,
					Att:     c.Att,
					Life:    c.Life,
					Effect:  c.Effect,
					Count:   c.Count,
				})
			}
		}
		if err := my.DB.Create(&rows).Error; err != nil {
			return dbErr(err)
		}
		return nil
	}
	// 已有卡池：同步数值与技能，避免旧库缺 effect
	for _, f := range factions {
		for _, c := range f.Data {
			if err := my.DB.Model(&models.DuelCard{}).
				Where("faction = ? AND name = ?", f.ID, c.Name).
				Updates(map[string]interface{}{
					"cost":   c.Cost,
					"att":    c.Att,
					"life":   c.Life,
					"effect": c.Effect,
					"count":  c.Count,
				}).Error; err != nil {
				return dbErr(err)
			}
		}
	}
	return nil
}

// Cards 返回两个阵营的卡池
func Cards() ([]Faction, error) {
	var rows []models.DuelCard
	if err := my.DB.Order("id asc").Find(&rows).Error; err != nil {
		return nil, dbErr(err)
	}
	out := make([]Faction, 0, len(factions))
	for _, f := range factions {
		item := Faction{ID: f.ID, Name: f.Name, Tone: f.Tone, Desc: f.Desc}
		for _, row := range rows {
			if row.Faction == f.ID {
				item.Cards = append(item.Cards, row)
			}
		}
		if item.Cards == nil {
			item.Cards = []models.DuelCard{}
		}
		out = append(out, item)
	}
	return out, nil
}

func loadTpl(faction string) ([]cardTpl, error) {
	var rows []models.DuelCard
	err := my.DB.Where("faction = ?", faction).Order("id asc").Find(&rows).Error
	if err != nil {
		return nil, dbErr(err)
	}
	if len(rows) == 0 {
		return nil, errNoCards
	}
	tpl := make([]cardTpl, 0, len(rows))
	for _, row := range rows {
		tpl = append(tpl, cardTpl{
			Cost: row.Cost, Name: row.Name, Att: row.Att, Life: row.Life, Effect: row.Effect, Count: row.Count,
		})
	}
	return tpl, nil
}
