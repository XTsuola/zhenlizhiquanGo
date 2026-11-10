package models

import "time"

// DuelCard 人魔对战卡牌模板（表 duel_card）
type DuelCard struct {
	ID      int    `json:"id" gorm:"primaryKey"`
	Faction string `json:"faction" gorm:"column:faction;size:16;index"`
	Cost    int    `json:"cost"`
	Name    string `json:"name" gorm:"size:32"`
	Att     int    `json:"att"`
	Life    int    `json:"life"`
	Effect  string `json:"effect" gorm:"size:128"`
	Count   int    `json:"count"`
}

// TableName 表名 duel_card
func (DuelCard) TableName() string { return "duel_card" }

// DuelRoom 一局两人房间（表 duel_room）。State 为双方牌库、手牌和九宫格的 JSON
type DuelRoom struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Status    string    `json:"status" gorm:"size:16"` // waiting / picking / battle / over
	Player1   string    `json:"player1" gorm:"column:player1;size:64"`
	Player2   string    `json:"player2" gorm:"column:player2;size:64"`
	Name1     string    `json:"name1" gorm:"column:name1;size:32"`
	Name2     string    `json:"name2" gorm:"column:name2;size:32"`
	Faction1  string    `json:"faction1" gorm:"column:faction1;size:16"`
	Faction2  string    `json:"faction2" gorm:"column:faction2;size:16"`
	Turn      int       `json:"turn"` // 当前回合数（从 1 起）；未开战为 0
	Winner    string    `json:"winner" gorm:"size:8"`
	Log       string    `json:"log" gorm:"column:battleLog;size:512"`
	State     string    `json:"-" gorm:"column:state;type:longtext"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:createdAt"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updatedAt"`
}

// TableName 表名 duel_room
func (DuelRoom) TableName() string { return "duel_room" }

// DuelRoomInfo 房间摘要，不含牌局
type DuelRoomInfo struct {
	ID       int    `json:"id"`
	Status   string `json:"status"`
	Player1  string `json:"player1"`
	Player2  string `json:"player2"`
	Name1    string `json:"name1"`
	Name2    string `json:"name2"`
	Faction1 string `json:"faction1"`
	Faction2 string `json:"faction2"`
	Turn     int    `json:"turn"`
	Winner   string `json:"winner"`
	Log      string `json:"log" gorm:"column:battleLog"`
}

// DuelAct 建房、加入和对战操作的请求体
type DuelAct struct {
	UserID  string `json:"userId"`
	Name    string `json:"name"`
	RoomID  int    `json:"roomId"`
	Faction string `json:"faction"`
	CardID  int    `json:"cardId"`
	Index   int    `json:"index"`
}

// DuelUnit 场上或手牌中的一张单位。Fresh 表示本轮布阵刚放下，可收回，且对对手隐藏
type DuelUnit struct {
	ID     int    `json:"id"`
	Cost   int    `json:"cost"`
	Name   string `json:"name"`
	Att    int    `json:"att"`
	Life   int    `json:"life"`
	Effect string `json:"effect,omitempty"`
	Fresh  bool   `json:"fresh,omitempty"`
}

// DuelFighter 一名玩家的私有牌局。九宫格 0-2 前排、3-5 中排、6-8 后排
type DuelFighter struct {
	UserID  string      `json:"userId"`
	Name    string      `json:"name"`
	Faction string      `json:"faction"`
	HP      int         `json:"hp"`
	Mana    int         `json:"mana"`
	MaxMana int         `json:"maxMana"`
	Deck    []DuelUnit  `json:"deck"`
	Hand    []DuelUnit  `json:"hand"`
	Grid    []*DuelUnit `json:"grid"`
	HadTurn bool        `json:"hadTurn"`
}

// DuelState 房间里的双方运行状态。Ready 表示该座位已结束本轮布阵
type DuelState struct {
	NextID int         `json:"nextId"`
	Ready1 bool        `json:"ready1"`
	Ready2 bool        `json:"ready2"`
	P1     DuelFighter `json:"p1"`
	P2     DuelFighter `json:"p2"`
}

// DuelEvent 一次交战。Col 为 1 到 3，Kind 为 trade 或 face。对撞时 AttackerSeat 为 0
type DuelEvent struct {
	Kind         string `json:"kind"`
	Col          int    `json:"col,omitempty"`
	AtkName      string `json:"atkName,omitempty"`
	DefName      string `json:"defName,omitempty"`
	Damage       int    `json:"damage,omitempty"`
	HitIDs       []int  `json:"hitIds,omitempty"`
	AttackerSeat int    `json:"attackerSeat,omitempty"`
	Text         string `json:"text"`
}

// DuelSide 推送给一端的玩家面板。对手不带 hand，只给 handCount
type DuelSide struct {
	UserID    string      `json:"userId"`
	Name      string      `json:"name"`
	Faction   string      `json:"faction"`
	HP        int         `json:"hp"`
	Mana      int         `json:"mana"`
	MaxMana   int         `json:"maxMana"`
	Deck      int         `json:"deck"`
	HandCount int         `json:"handCount"`
	Hand      []DuelUnit  `json:"hand,omitempty"`
	Grid      []*DuelUnit `json:"grid,omitempty"`
}

// DuelView 某一玩家看到的房间。Winner 为座位 "1" / "2"，双方同归时为空
type DuelView struct {
	ID         int         `json:"id"`
	Status     string      `json:"status"`
	YouSeat    int         `json:"youSeat"`
	Turn       int         `json:"turn"` // 当前回合数，与 round 相同
	Round      int         `json:"round"`
	YouReady   bool        `json:"youReady"`
	EnemyReady bool        `json:"enemyReady"`
	Winner     string      `json:"winner"`
	Msg        string      `json:"msg"`
	Events     []DuelEvent `json:"events,omitempty"`
	// RevealYou / RevealEnemy 仅交战结算帧下发，为出击前九宫格（含本轮 fresh）
	RevealYou   []*DuelUnit `json:"revealYou,omitempty"`
	RevealEnemy []*DuelUnit `json:"revealEnemy,omitempty"`
	You         DuelSide    `json:"you"`
	Enemy       *DuelSide   `json:"enemy,omitempty"`
}

// DuelPush WebSocket 出站消息
type DuelPush struct {
	Code int       `json:"code"`
	Type string    `json:"type"`
	Msg  string    `json:"msg"`
	Data *DuelView `json:"data,omitempty"`
}
