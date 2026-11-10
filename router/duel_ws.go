package router

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"go_project/duel"
	"go_project/models"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type duelClient struct {
	roomID int
	userID string
	conn   *websocket.Conn
	mu     sync.Mutex
}

var (
	duelHubMu   sync.Mutex
	duelClients = map[int]map[string]*duelClient{}
)

func init() {
	duel.SetListener(pushDuel)
}

func pushDuel(roomID int, res duel.ActionResult) {
	duelHubMu.Lock()
	list := make([]*duelClient, 0, 2)
	for _, cl := range duelClients[roomID] {
		list = append(list, cl)
	}
	duelHubMu.Unlock()

	for _, cl := range list {
		view, ok := res.Views[cl.userID]
		if !ok {
			continue
		}
		cl.write(models.DuelPush{Code: 200, Type: "state", Msg: view.Msg, Data: &view})
	}
}

func (cl *duelClient) write(v any) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	_ = cl.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err := cl.conn.WriteJSON(v); err != nil {
		log.Println("duel ws 写入失败:", err)
	}
}

func addDuelClient(cl *duelClient) {
	duelHubMu.Lock()
	defer duelHubMu.Unlock()
	room := duelClients[cl.roomID]
	if room == nil {
		room = map[string]*duelClient{}
		duelClients[cl.roomID] = room
	}
	if old := room[cl.userID]; old != nil && old != cl {
		_ = old.conn.Close()
	}
	room[cl.userID] = cl
}

func removeDuelClient(cl *duelClient) {
	duelHubMu.Lock()
	defer duelHubMu.Unlock()
	room := duelClients[cl.roomID]
	if room[cl.userID] == cl {
		delete(room, cl.userID)
	}
	if len(room) == 0 {
		delete(duelClients, cl.roomID)
	}
}

// duelWS 人魔对战。query: userId, roomId
// 入站 type: pick / place / recall / end / resign / restart / sync
func duelWS(c *gin.Context) {
	userID := c.Query("userId")
	roomID, _ := strconv.Atoi(c.Query("roomId"))
	if userID == "" || roomID <= 0 {
		c.String(http.StatusBadRequest, "userId 与 roomId 必传")
		return
	}
	if _, err := duel.View(roomID, userID); err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("duel ws 升级失败:", err)
		return
	}
	cl := &duelClient{roomID: roomID, userID: userID, conn: conn}
	addDuelClient(cl)
	defer func() {
		removeDuelClient(cl)
		_ = conn.Close()
	}()

	if view, err := duel.View(roomID, userID); err == nil {
		cl.write(models.DuelPush{Code: 200, Type: "state", Msg: view.Msg, Data: &view})
	}

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("duel ws 读取结束:", err)
			return
		}
		var in struct {
			Type    string `json:"type"`
			Faction string `json:"faction"`
			CardID  int    `json:"cardId"`
			Index   int    `json:"index"`
		}
		if err = json.Unmarshal(msg, &in); err != nil {
			cl.write(models.DuelPush{Code: 400, Type: "error", Msg: "消息格式错误"})
			continue
		}
		var actErr error
		switch in.Type {
		case "pick":
			_, actErr = duel.Pick(roomID, userID, in.Faction)
		case "place":
			_, actErr = duel.Place(roomID, userID, in.CardID, in.Index)
		case "recall":
			_, actErr = duel.Recall(roomID, userID, in.Index)
		case "end":
			_, actErr = duel.End(roomID, userID)
		case "resign":
			_, actErr = duel.Resign(roomID, userID)
		case "restart":
			_, actErr = duel.Restart(roomID, userID)
		case "sync":
			view, err := duel.View(roomID, userID)
			if err != nil {
				actErr = err
				break
			}
			cl.write(models.DuelPush{Code: 200, Type: "state", Msg: view.Msg, Data: &view})
		default:
			actErr = errors.New("未知操作")
		}
		if actErr != nil {
			code := 400
			if errors.Is(actErr, duel.ErrDB) {
				code = 500
			}
			cl.write(models.DuelPush{Code: code, Type: "error", Msg: actErr.Error()})
		}
	}
}
