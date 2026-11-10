package controllers

import (
	"errors"

	"go_project/duel"
	"go_project/models"

	"github.com/gin-gonic/gin"
)

func writeDuelErr(c *gin.Context, err error) {
	if errors.Is(err, duel.ErrDB) {
		MyErr(err.Error(), c)
		return
	}
	BadRequest(err.Error(), c)
}

func duelView(c *gin.Context, res *duel.ActionResult, userID string) {
	view, ok := res.Views[userID]
	if !ok {
		BadRequest("你不在此房间", c)
		return
	}
	SearchOne("操作成功", c, view)
}

// duelCards 人族、魔族卡池
func duelCards(c *gin.Context) {
	list, err := duel.Cards()
	if err != nil {
		writeDuelErr(c, err)
		return
	}
	SearchOne("查询成功", c, gin.H{"factions": list})
}

// duelRoomList 等待加入的房间
func duelRoomList(c *gin.Context) {
	list, err := duel.ListWaiting()
	if err != nil {
		writeDuelErr(c, err)
		return
	}
	SearchList("查询成功", c, list)
}

// duelNameCheck 登录前查重名。query: name, userId（本人占用不算重名）
func duelNameCheck(c *gin.Context) {
	name := c.Query("name")
	userID := c.Query("userId")
	taken, err := duel.NameTakenByOther(name, userID)
	if err != nil {
		writeDuelErr(c, err)
		return
	}
	if taken {
		BadRequest("昵称重名", c)
		return
	}
	SearchOne("昵称可用", c, gin.H{"ok": true, "name": name})
}

// duelRoomCreate 创建房间，自己为座位 1
func duelRoomCreate(c *gin.Context) {
	req, ok := bindJSON[models.DuelAct](c)
	if !ok {
		return
	}
	res, err := duel.Create(req.UserID, req.Name)
	if err != nil {
		writeDuelErr(c, err)
		return
	}
	duelView(c, res, req.UserID)
}

// duelRoomJoin 加入房间。userId 已在房内则返回当前视角
func duelRoomJoin(c *gin.Context) {
	req, ok := bindJSON[models.DuelAct](c)
	if !ok {
		return
	}
	res, err := duel.Join(req.RoomID, req.UserID, req.Name)
	if err != nil {
		writeDuelErr(c, err)
		return
	}
	duelView(c, res, req.UserID)
}

// duelRoomDetail 按玩家视角读取房间。query: id, userId
func duelRoomDetail(c *gin.Context) {
	view, err := duel.View(queryInt(c, "id"), c.Query("userId"))
	if err != nil {
		writeDuelErr(c, err)
		return
	}
	SearchOne("查询成功", c, view)
}

// duelPick 选择阵营 renzu 或 mozu
func duelPick(c *gin.Context) {
	duelAct(c, func(req models.DuelAct) (*duel.ActionResult, error) {
		return duel.Pick(req.RoomID, req.UserID, req.Faction)
	})
}

// duelPlace 把手牌放入九宫格空位
func duelPlace(c *gin.Context) {
	duelAct(c, func(req models.DuelAct) (*duel.ActionResult, error) {
		return duel.Place(req.RoomID, req.UserID, req.CardID, req.Index)
	})
}

// duelRecall 收回本轮刚放下的单位
func duelRecall(c *gin.Context) {
	duelAct(c, func(req models.DuelAct) (*duel.ActionResult, error) {
		return duel.Recall(req.RoomID, req.UserID, req.Index)
	})
}

// duelEnd 出击锁定布阵；双方都出击后结算
func duelEnd(c *gin.Context) {
	duelAct(c, func(req models.DuelAct) (*duel.ActionResult, error) {
		return duel.End(req.RoomID, req.UserID)
	})
}

// duelResign 认输
func duelResign(c *gin.Context) {
	duelAct(c, func(req models.DuelAct) (*duel.ActionResult, error) {
		return duel.Resign(req.RoomID, req.UserID)
	})
}

// duelRestart 结束后回到选阵营
func duelRestart(c *gin.Context) {
	duelAct(c, func(req models.DuelAct) (*duel.ActionResult, error) {
		return duel.Restart(req.RoomID, req.UserID)
	})
}

func duelAct(c *gin.Context, fn func(models.DuelAct) (*duel.ActionResult, error)) {
	req, ok := bindJSON[models.DuelAct](c)
	if !ok {
		return
	}
	res, err := fn(req)
	if err != nil {
		writeDuelErr(c, err)
		return
	}
	duelView(c, res, req.UserID)
}
