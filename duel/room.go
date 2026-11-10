package duel

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	my "go_project/config"
	"go_project/models"

	"gorm.io/gorm"
)

// ActionResult 一次操作后，按 userId 给出各自视角
type ActionResult struct {
	RoomID int
	Views  map[string]models.DuelView
}

var (
	roomLocks sync.Mutex
	locks     = map[int]*sync.Mutex{}

	listenerMu sync.Mutex
	onChange   func(roomID int, res ActionResult)
)

// SetListener 注册状态推送。WebSocket 在保存成功后收到双方视角
func SetListener(fn func(roomID int, res ActionResult)) {
	listenerMu.Lock()
	onChange = fn
	listenerMu.Unlock()
}

func emit(roomID int, res *ActionResult) {
	if res == nil {
		return
	}
	listenerMu.Lock()
	fn := onChange
	listenerMu.Unlock()
	if fn != nil {
		fn(roomID, *res)
	}
}

func lockRoom(id int) func() {
	roomLocks.Lock()
	m, ok := locks[id]
	if !ok {
		m = &sync.Mutex{}
		locks[id] = m
	}
	roomLocks.Unlock()
	m.Lock()
	return m.Unlock
}

func normUser(id string) string {
	return strings.TrimSpace(id)
}

func normName(name, fallback string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return fallback
	}
	rs := []rune(name)
	if len(rs) > 16 {
		return string(rs[:16])
	}
	return name
}

func seatOf(row *models.DuelRoom, userID string) int {
	switch userID {
	case row.Player1:
		return 1
	case row.Player2:
		if userID != "" {
			return 2
		}
	}
	return 0
}

func fighter(state *models.DuelState, seat int) *models.DuelFighter {
	if seat == 1 {
		return &state.P1
	}
	return &state.P2
}

func loadRoom(id int) (*models.DuelRoom, *models.DuelState, error) {
	var row models.DuelRoom
	err := my.DB.First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, errors.New("房间不存在")
	}
	if err != nil {
		return nil, nil, dbErr(err)
	}
	state := &models.DuelState{}
	if row.State != "" {
		if err = json.Unmarshal([]byte(row.State), state); err != nil {
			return nil, nil, dbErr(err)
		}
	}
	ensureGrid(&state.P1)
	ensureGrid(&state.P2)
	return &row, state, nil
}

func saveRoom(row *models.DuelRoom, state *models.DuelState) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return dbErr(err)
	}
	row.State = string(raw)
	row.UpdatedAt = time.Now()
	err = my.DB.Model(&models.DuelRoom{}).Where("id = ?", row.ID).Updates(map[string]interface{}{
		"status":    row.Status,
		"player1":   row.Player1,
		"player2":   row.Player2,
		"name1":     row.Name1,
		"name2":     row.Name2,
		"faction1":  row.Faction1,
		"faction2":  row.Faction2,
		"turn":      row.Turn,
		"winner":    row.Winner,
		"battleLog": row.Log,
		"state":     row.State,
		"updatedAt": row.UpdatedAt,
	}).Error
	return dbErr(err)
}

func mutate(id int, fn func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error)) (*ActionResult, error) {
	if id <= 0 {
		return nil, errors.New("房间不存在")
	}
	unlock := lockRoom(id)
	res, err := func() (*ActionResult, error) {
		defer unlock()
		row, state, err := loadRoom(id)
		if err != nil {
			return nil, err
		}
		res, err := fn(row, state)
		if err != nil {
			return nil, err
		}
		if err = saveRoom(row, state); err != nil {
			return nil, err
		}
		return res, nil
	}()
	if err != nil {
		return nil, err
	}
	emit(id, res)
	return res, nil
}

func cloneGrid(g []*models.DuelUnit) []*models.DuelUnit {
	out := make([]*models.DuelUnit, gridN)
	for i := 0; i < gridN && i < len(g); i++ {
		if g[i] == nil {
			continue
		}
		u := *g[i]
		out[i] = &u
	}
	return out
}

func sideView(userID, name, faction string, f *models.DuelFighter, inGame, showHand, hideFresh bool) models.DuelSide {
	side := models.DuelSide{UserID: userID, Name: name, Faction: faction}
	if !inGame || f == nil {
		return side
	}
	side.HP = f.HP
	side.MaxMana = f.MaxMana
	side.Deck = len(f.Deck)
	if hideFresh {
		// 布阵阶段对对手隐藏本轮新放单位，法力/手牌按未放置呈现
		freshN, spent := countFresh(f)
		side.Mana = f.Mana + spent
		if side.Mana > f.MaxMana {
			side.Mana = f.MaxMana
		}
		side.HandCount = len(f.Hand) + freshN
		side.Grid = cloneGridPublic(f.Grid)
	} else {
		side.Mana = f.Mana
		side.HandCount = len(f.Hand)
		side.Grid = cloneGrid(f.Grid)
		if showHand {
			side.Hand = append([]models.DuelUnit(nil), f.Hand...)
		}
	}
	return side
}

// cloneGridPublic 只复制非本轮新放单位（对对手可见的场上单位）
func cloneGridPublic(g []*models.DuelUnit) []*models.DuelUnit {
	out := make([]*models.DuelUnit, gridN)
	for i := 0; i < gridN && i < len(g); i++ {
		if g[i] == nil || g[i].Fresh {
			continue
		}
		u := *g[i]
		u.Fresh = false
		out[i] = &u
	}
	return out
}

func who(row *models.DuelRoom, seat int) (string, string, string) {
	if seat == 1 {
		return row.Player1, row.Name1, row.Faction1
	}
	return row.Player2, row.Name2, row.Faction2
}

func buildViews(row *models.DuelRoom, state *models.DuelState, msg1, msg2 string, events []models.DuelEvent) map[string]models.DuelView {
	if state == nil {
		state = &models.DuelState{}
	}
	if msg1 == "" {
		msg1 = row.Log
	}
	if msg2 == "" {
		msg2 = msg1
	}
	inGame := row.Status == "battle" || row.Status == "over"
	// 布阵中且本次不是交战结算帧时，对对手隐藏本轮新放单位
	hideEnemyFresh := row.Status == "battle" && len(events) == 0
	views := make(map[string]models.DuelView, 2)
	for seat := 1; seat <= 2; seat++ {
		uid, name, faction := who(row, seat)
		if uid == "" {
			continue
		}
		other := 3 - seat
		ouid, oname, ofaction := who(row, other)
		msg := msg1
		if seat == 2 {
			msg = msg2
		}
		view := models.DuelView{
			ID:         row.ID,
			Status:     row.Status,
			YouSeat:    seat,
			Turn:       row.Turn,
			Round:      row.Turn,
			YouReady:   isReady(state, seat),
			EnemyReady: isReady(state, other),
			Winner:     row.Winner,
			Msg:        msg,
			Events:     events,
			You:        sideView(uid, name, faction, fighter(state, seat), inGame, true, false),
		}
		if ouid != "" {
			enemy := sideView(ouid, oname, ofaction, fighter(state, other), inGame, false, hideEnemyFresh)
			view.Enemy = &enemy
		}
		views[uid] = view
	}
	return views
}

func pack(row *models.DuelRoom, state *models.DuelState, msg1, msg2 string, events []models.DuelEvent) *ActionResult {
	return &ActionResult{RoomID: row.ID, Views: buildViews(row, state, msg1, msg2, events)}
}

// NameTakenByOther 未结束对局中，是否已有其他 userId 占用该昵称
func NameTakenByOther(name, exceptUserID string) (bool, error) {
	name = strings.TrimSpace(name)
	exceptUserID = normUser(exceptUserID)
	if name == "" {
		return false, nil
	}
	var n int64
	err := my.DB.Model(&models.DuelRoom{}).
		Where(
			"status <> ? AND ((name1 = ? AND player1 <> ?) OR (name2 = ? AND player2 <> '' AND player2 <> ?))",
			"over", name, exceptUserID, name, exceptUserID,
		).
		Count(&n).Error
	if err != nil {
		return false, dbErr(err)
	}
	return n > 0, nil
}

// Create 开一间等待中的房间，创建者坐座位 1
func Create(userID, name string) (*ActionResult, error) {
	userID = normUser(userID)
	if userID == "" {
		return nil, errors.New("缺少 userId")
	}
	display := normName(name, "玩家1")
	taken, err := NameTakenByOther(display, userID)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, errors.New("昵称已被使用")
	}
	now := time.Now()
	row := models.DuelRoom{
		Status:    "waiting",
		Player1:   userID,
		Name1:     display,
		Log:       "等待对手加入",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := my.DB.Create(&row).Error; err != nil {
		return nil, dbErr(err)
	}
	res := pack(&row, &models.DuelState{}, row.Log, "", nil)
	emit(row.ID, res)
	return res, nil
}

// reclaimByName 用相同昵称接管座位（换设备 / 新 userId 重连）。认输或终局后不可再认领。
func reclaimByName(row *models.DuelRoom, state *models.DuelState, userID, name string) (int, bool) {
	name = strings.TrimSpace(name)
	if name == "" || row.Status == "over" {
		return 0, false
	}
	if row.Name1 == name {
		row.Player1 = userID
		if state != nil {
			state.P1.UserID = userID
		}
		return 1, true
	}
	if row.Player2 != "" && row.Name2 == name {
		row.Player2 = userID
		if state != nil {
			state.P2.UserID = userID
		}
		return 2, true
	}
	return 0, false
}

// Join 加入或重连。同一 userId 直接回座位；同名可在未结束对局中接管原座位。
func Join(roomID int, userID, name string) (*ActionResult, error) {
	userID = normUser(userID)
	if userID == "" {
		return nil, errors.New("缺少 userId")
	}
	return mutate(roomID, func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error) {
		if s := seatOf(row, userID); s != 0 {
			if name != "" {
				if s == 1 {
					row.Name1 = normName(name, row.Name1)
				} else {
					row.Name2 = normName(name, row.Name2)
				}
			}
			back, other := "回到房间", "对手回到房间"
			if s == 2 {
				back, other = other, back
			}
			return pack(row, state, back, other, nil), nil
		}
		display := normName(name, "")
		if s, ok := reclaimByName(row, state, userID, display); ok {
			back, other := "同名重连成功", "对手已重连"
			if s == 2 {
				back, other = other, back
			}
			return pack(row, state, back, other, nil), nil
		}
		if row.Status == "over" {
			return nil, errors.New("对局已结束")
		}
		if row.Player2 != "" || row.Status == "battle" || row.Status == "picking" {
			return nil, errors.New("房间已满")
		}
		if display != "" && display == row.Name1 {
			return nil, errors.New("昵称重名")
		}
		if display != "" {
			taken, err := NameTakenByOther(display, userID)
			if err != nil {
				return nil, err
			}
			if taken {
				return nil, errors.New("昵称已被使用")
			}
		}
		row.Player2 = userID
		row.Name2 = normName(name, "玩家2")
		row.Status = "picking"
		row.Log = "请选择阵营"
		msg1, msg2 := "对手已加入，请选择阵营", "已加入房间，请选择阵营"
		if err := tryStart(row, state, &msg1, &msg2); err != nil {
			return nil, err
		}
		return pack(row, state, msg1, msg2, nil), nil
	})
}

// Pick 选择 renzu 或 mozu。双方都选完后发牌，一起进入布阵
func Pick(roomID int, userID, faction string) (*ActionResult, error) {
	userID = normUser(userID)
	if !validFaction(faction) {
		return nil, errors.New("阵营无效")
	}
	return mutate(roomID, func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error) {
		s := seatOf(row, userID)
		if s == 0 {
			return nil, errors.New("你不在此房间")
		}
		if row.Status != "waiting" && row.Status != "picking" {
			return nil, errors.New("对战已开始")
		}
		if s == 1 {
			row.Faction1 = faction
		} else {
			row.Faction2 = faction
		}
		if row.Player2 != "" {
			row.Status = "picking"
		}
		label := factionLabel(faction)
		row.Log = "已选择" + label
		msg1, msg2 := "你选择了"+label, "对手选择了"+label
		if s == 2 {
			msg1, msg2 = "对手选择了"+label, "你选择了"+label
		}
		if err := tryStart(row, state, &msg1, &msg2); err != nil {
			return nil, err
		}
		return pack(row, state, msg1, msg2, nil), nil
	})
}

func tryStart(row *models.DuelRoom, state *models.DuelState, msg1, msg2 *string) error {
	if row.Player2 == "" || row.Faction1 == "" || row.Faction2 == "" {
		return nil
	}
	if row.Status == "battle" || row.Status == "over" {
		return nil
	}
	c1, err := loadTpl(row.Faction1)
	if err != nil {
		return err
	}
	c2, err := loadTpl(row.Faction2)
	if err != nil {
		return err
	}
	next := 1
	state.P1 = newFighter(row.Player1, row.Name1, row.Faction1, c1, &next)
	state.P2 = newFighter(row.Player2, row.Name2, row.Faction2, c2, &next)
	state.NextID = next
	state.Ready1, state.Ready2 = false, false
	beginTurn(&state.P1)
	beginTurn(&state.P2)
	row.Status = "battle"
	row.Turn = 1
	row.Winner = ""
	row.Log = "双方布阵"
	*msg1 = deployTip(row.Turn, &state.P1)
	*msg2 = deployTip(row.Turn, &state.P2)
	return nil
}

func isReady(state *models.DuelState, seat int) bool {
	if state == nil {
		return false
	}
	if seat == 1 {
		return state.Ready1
	}
	return state.Ready2
}

func setReady(state *models.DuelState, seat int, ready bool) {
	if seat == 1 {
		state.Ready1 = ready
		return
	}
	state.Ready2 = ready
}

// Place 把一张手牌放入自己九宫格的空位（本轮可再收回）
func Place(roomID int, userID string, cardID, index int) (*ActionResult, error) {
	userID = normUser(userID)
	return mutate(roomID, func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error) {
		s, err := playing(row, userID)
		if err != nil {
			return nil, err
		}
		if isReady(state, s) {
			return nil, errors.New("你已出击")
		}
		card, err := placeCard(fighter(state, s), cardID, index)
		if err != nil {
			return nil, err
		}
		row.Log = "双方布阵中"
		you := "你将「" + card.Name + "」放入" + rowName(index) + "排 · 可点单位收回"
		opp := "对手仍在布阵"
		if s == 2 {
			return pack(row, state, opp, you, nil), nil
		}
		return pack(row, state, you, opp, nil), nil
	})
}

// Recall 收回本轮刚放下的单位
func Recall(roomID int, userID string, index int) (*ActionResult, error) {
	userID = normUser(userID)
	return mutate(roomID, func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error) {
		s, err := playing(row, userID)
		if err != nil {
			return nil, err
		}
		if isReady(state, s) {
			return nil, errors.New("你已出击")
		}
		card, err := recallCard(fighter(state, s), index)
		if err != nil {
			return nil, err
		}
		row.Log = "双方布阵中"
		you := "你收回了「" + card.Name + "」"
		opp := "对手仍在布阵"
		if s == 2 {
			return pack(row, state, opp, you, nil), nil
		}
		return pack(row, state, you, opp, nil), nil
	})
}

// End 出击锁定自己的布阵。双方都出击后才结算伤害，然后一起进入下一轮
func End(roomID int, userID string) (*ActionResult, error) {
	userID = normUser(userID)
	return mutate(roomID, func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error) {
		s, err := playing(row, userID)
		if err != nil {
			return nil, err
		}
		if isReady(state, s) {
			return nil, errors.New("你已出击")
		}
		setReady(state, s, true)
		if !state.Ready1 || !state.Ready2 {
			row.Log = "等待对方出击"
			you, opp := "等待对手出击", "对手已出击"
			if s == 2 {
				return pack(row, state, opp, you, nil), nil
			}
			return pack(row, state, you, opp, nil), nil
		}
		return settle(row, state), nil
	})
}

func settle(row *models.DuelRoom, state *models.DuelState) *ActionResult {
	// 先拍下出击前场面，供前端展示本轮双方上了什么
	pre1 := cloneGrid(state.P1.Grid)
	pre2 := cloneGrid(state.P2.Grid)
	events := resolveClash(&state.P1, &state.P2)
	state.Ready1, state.Ready2 = false, false
	p1Dead := state.P1.HP <= 0
	p2Dead := state.P2.HP <= 0
	var res *ActionResult
	if p1Dead || p2Dead {
		row.Status = "over"
		if p1Dead && p2Dead {
			row.Winner = ""
			row.Log = "双方生命归零"
			res = pack(row, state, "双方生命归零", "双方生命归零", events)
		} else {
			row.Log = "英雄生命归零"
			win, lose := "对手生命归零，你赢了", "你的生命归零，对战结束"
			if p1Dead {
				row.Winner = "2"
				res = pack(row, state, lose, win, events)
			} else {
				row.Winner = "1"
				res = pack(row, state, win, lose, events)
			}
		}
	} else {
		row.Turn++
		beginTurn(&state.P1)
		beginTurn(&state.P2)
		row.Log = "双方布阵"
		res = pack(row, state, deployTip(row.Turn, &state.P1), deployTip(row.Turn, &state.P2), events)
	}
	attachReveal(res, pre1, pre2)
	return res
}

func attachReveal(res *ActionResult, pre1, pre2 []*models.DuelUnit) {
	if res == nil {
		return
	}
	for uid, view := range res.Views {
		v := view
		if v.YouSeat == 1 {
			v.RevealYou = pre1
			v.RevealEnemy = pre2
		} else {
			v.RevealYou = pre2
			v.RevealEnemy = pre1
		}
		res.Views[uid] = v
	}
}

func deployTip(round int, f *models.DuelFighter) string {
	if round < 1 {
		round = 1
	}
	return "第" + itoa(round) + "回合布阵 · 法力 " + itoa(f.Mana) + "/" + itoa(f.MaxMana) + "，确认后出击"
}

func seatText(seat int) string {
	if seat == 2 {
		return "2"
	}
	return "1"
}

func playing(row *models.DuelRoom, userID string) (int, error) {
	s := seatOf(row, userID)
	if s == 0 {
		return 0, errors.New("你不在此房间")
	}
	if row.Status != "battle" || row.Winner != "" {
		return 0, errors.New("对战还没开始")
	}
	return s, nil
}

// Resign 认输，对手获胜
func Resign(roomID int, userID string) (*ActionResult, error) {
	userID = normUser(userID)
	return mutate(roomID, func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error) {
		s := seatOf(row, userID)
		if s == 0 {
			return nil, errors.New("你不在此房间")
		}
		if row.Status != "battle" {
			return nil, errors.New("当前不能认输")
		}
		row.Status = "over"
		row.Winner = seatText(3 - s)
		row.Log = "有玩家认输"
		you, opp := "你已认输", "对手认输，你赢了"
		if s == 2 {
			return pack(row, state, opp, you, nil), nil
		}
		return pack(row, state, you, opp, nil), nil
	})
}

// Restart 结束后回到选阵营，双方重新选择
func Restart(roomID int, userID string) (*ActionResult, error) {
	userID = normUser(userID)
	return mutate(roomID, func(row *models.DuelRoom, state *models.DuelState) (*ActionResult, error) {
		if seatOf(row, userID) == 0 {
			return nil, errors.New("你不在此房间")
		}
		if row.Status != "over" {
			return nil, errors.New("对战未结束")
		}
		row.Faction1, row.Faction2 = "", ""
		row.Winner = ""
		row.Turn = 0
		row.Status = "picking"
		if row.Player2 == "" {
			row.Status = "waiting"
		}
		*state = models.DuelState{}
		ensureGrid(&state.P1)
		ensureGrid(&state.P2)
		row.Log = "请重新选择阵营"
		return pack(row, state, row.Log, row.Log, nil), nil
	})
}

// View 读取某一玩家的当前视角
func View(roomID int, userID string) (models.DuelView, error) {
	userID = normUser(userID)
	if roomID <= 0 {
		return models.DuelView{}, errors.New("房间不存在")
	}
	unlock := lockRoom(roomID)
	defer unlock()
	row, state, err := loadRoom(roomID)
	if err != nil {
		return models.DuelView{}, err
	}
	if seatOf(row, userID) == 0 {
		return models.DuelView{}, errors.New("你不在此房间")
	}
	return buildViews(row, state, liveMsg(row, state, 1), liveMsg(row, state, 2), nil)[userID], nil
}

func liveMsg(row *models.DuelRoom, state *models.DuelState, seat int) string {
	if row.Status == "over" {
		if row.Winner == "" {
			return "双方生命归零"
		}
		if seatText(seat) == row.Winner {
			if strings.Contains(row.Log, "认输") {
				return "对手认输，你赢了"
			}
			return "对手生命归零，你赢了"
		}
		if strings.Contains(row.Log, "认输") {
			return "你已认输"
		}
		return "你的生命归零，对战结束"
	}
	if row.Status == "battle" {
		if isReady(state, seat) {
			return "等待对手出击"
		}
		if isReady(state, 3-seat) {
			return "对手已出击，你还可调整后出击"
		}
		return deployTip(row.Turn, fighter(state, seat))
	}
	if row.Log != "" {
		return row.Log
	}
	return "等待对手"
}

// ListWaiting 最近 50 个等待加入的房间
func ListWaiting() ([]models.DuelRoomInfo, error) {
	var rows []models.DuelRoomInfo
	err := my.DB.Model(&models.DuelRoom{}).
		Select("id", "status", "player1", "player2", "name1", "name2", "faction1", "faction2", "turn", "winner", "battleLog").
		Where("status = ?", "waiting").
		Order("id desc").
		Limit(50).
		Find(&rows).Error
	if err != nil {
		return nil, dbErr(err)
	}
	if rows == nil {
		rows = []models.DuelRoomInfo{}
	}
	return rows, nil
}
