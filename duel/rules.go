package duel

import (
	"errors"
	"math/rand"
	"time"

	"go_project/models"
)

const (
	maxHP     = 30
	maxMana   = 10
	startHand = 4
	gridN     = 9
)

var (
	// ErrDB 数据库读写失败，接口应返回 500
	ErrDB      = errors.New("数据库错误")
	errNoCards = errors.New("卡组数据缺失")
)

func dbErr(err error) error {
	if err == nil {
		return nil
	}
	return errors.Join(ErrDB, err)
}

func buildDeck(cards []cardTpl, nextID *int) []models.DuelUnit {
	list := make([]models.DuelUnit, 0, 20)
	for _, c := range cards {
		for i := 0; i < c.Count; i++ {
			list = append(list, models.DuelUnit{
				ID: *nextID, Cost: c.Cost, Name: c.Name, Att: c.Att, Life: c.Life, Effect: c.Effect,
			})
			*nextID++
		}
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(list), func(i, j int) {
		list[i], list[j] = list[j], list[i]
	})
	return list
}

func newFighter(userID, name, faction string, cards []cardTpl, nextID *int) models.DuelFighter {
	deck := buildDeck(cards, nextID)
	n := startHand
	if n > len(deck) {
		n = len(deck)
	}
	hand := append([]models.DuelUnit(nil), deck[:n]...)
	rest := append([]models.DuelUnit(nil), deck[n:]...)
	return models.DuelFighter{
		UserID:  userID,
		Name:    name,
		Faction: faction,
		HP:      maxHP,
		Mana:    0,
		MaxMana: 1,
		Deck:    rest,
		Hand:    hand,
		Grid:    make([]*models.DuelUnit, gridN),
	}
}

// beginTurn 法力上限 +1 并回满。本局第一次行动不摸牌，之后每回合摸 1 张
func beginTurn(f *models.DuelFighter) bool {
	draw := f.HadTurn
	f.HadTurn = true
	if f.MaxMana < maxMana {
		f.MaxMana++
	}
	f.Mana = f.MaxMana
	if !draw || len(f.Deck) == 0 {
		return false
	}
	f.Hand = append(f.Hand, f.Deck[0])
	f.Deck = append([]models.DuelUnit(nil), f.Deck[1:]...)
	return true
}

func ensureGrid(f *models.DuelFighter) {
	if len(f.Grid) == gridN {
		return
	}
	g := make([]*models.DuelUnit, gridN)
	copy(g, f.Grid)
	f.Grid = g
}

func placeCard(f *models.DuelFighter, cardID, index int) (models.DuelUnit, error) {
	ensureGrid(f)
	if index < 0 || index >= gridN {
		return models.DuelUnit{}, errors.New("格子位置无效")
	}
	if f.Grid[index] != nil {
		return models.DuelUnit{}, errors.New("该格已有单位")
	}
	found := -1
	for i, c := range f.Hand {
		if c.ID == cardID {
			found = i
			break
		}
	}
	if found < 0 {
		return models.DuelUnit{}, errors.New("手牌中没有这张牌")
	}
	card := f.Hand[found]
	if f.Mana < card.Cost {
		return models.DuelUnit{}, errors.New("法力不足")
	}
	f.Mana -= card.Cost
	next := make([]models.DuelUnit, 0, len(f.Hand)-1)
	next = append(next, f.Hand[:found]...)
	next = append(next, f.Hand[found+1:]...)
	f.Hand = next
	put := card
	put.Fresh = true
	f.Grid[index] = &put
	return put, nil
}

// recallCard 收回本轮刚放下的单位，退还法力
func recallCard(f *models.DuelFighter, index int) (models.DuelUnit, error) {
	ensureGrid(f)
	if index < 0 || index >= gridN {
		return models.DuelUnit{}, errors.New("格子位置无效")
	}
	u := f.Grid[index]
	if u == nil {
		return models.DuelUnit{}, errors.New("该格没有单位")
	}
	if !u.Fresh {
		return models.DuelUnit{}, errors.New("只能收回本轮布阵的卡")
	}
	card := *u
	card.Fresh = false
	f.Grid[index] = nil
	f.Mana += card.Cost
	if f.Mana > f.MaxMana {
		f.Mana = f.MaxMana
	}
	f.Hand = append(f.Hand, card)
	return card, nil
}

func clearFresh(f *models.DuelFighter) {
	for _, u := range f.Grid {
		if u != nil {
			u.Fresh = false
		}
	}
}

func countFresh(f *models.DuelFighter) (n, manaSpent int) {
	for _, u := range f.Grid {
		if u != nil && u.Fresh {
			n++
			manaSpent += u.Cost
		}
	}
	return
}

func rowName(index int) string {
	if index < 3 {
		return "前"
	}
	if index < 6 {
		return "中"
	}
	return "后"
}

func frontIndex(grid []*models.DuelUnit, col int) int {
	for _, i := range []int{col, col + 3, col + 6} {
		if i >= 0 && i < len(grid) && grid[i] != nil && grid[i].Life > 0 {
			return i
		}
	}
	return -1
}

// aliveAt 取仍存活的单位；已被前排践踏打死的后排不再参与后续出手。
func aliveAt(f *models.DuelFighter, di int) *models.DuelUnit {
	if f == nil || di < 0 || di >= len(f.Grid) {
		return nil
	}
	u := f.Grid[di]
	if u == nil || u.Life <= 0 {
		return nil
	}
	return u
}

func clearDead(f *models.DuelFighter) {
	for i, u := range f.Grid {
		if u != nil && u.Life <= 0 {
			f.Grid[i] = nil
		}
	}
}

func tradeEvent(col int, a, b *models.DuelUnit) models.DuelEvent {
	return models.DuelEvent{
		Kind:    "trade",
		Col:     col + 1,
		AtkName: a.Name,
		DefName: b.Name,
		HitIDs:  []int{a.ID, b.ID},
		Text:    "「" + a.Name + "」与「" + b.Name + "」在第 " + itoa(col+1) + " 列交战",
	}
}

func faceEvent(col, seat, dmg int, striker *models.DuelUnit) models.DuelEvent {
	return models.DuelEvent{
		Kind:         "face",
		Col:          col + 1,
		AtkName:      striker.Name,
		Damage:       dmg,
		AttackerSeat: seat,
		HitIDs:       []int{striker.ID},
		Text:         "「" + striker.Name + "」直击，造成 " + itoa(dmg) + " 点伤害",
	}
}

func hitFace(def *models.DuelFighter, dmg int) int {
	if dmg <= 0 {
		return 0
	}
	def.HP -= dmg
	if def.HP < 0 {
		def.HP = 0
	}
	return dmg
}

// oneStrike 一次进攻。践踏：伤害沿该列前→中→后分配，溢出打英雄；反击同时结算，攻击方阵亡不取消已分配的溢出。
func oneStrike(atk *models.DuelUnit, atkSide, defSide *models.DuelFighter, col, seat int) []models.DuelEvent {
	if atk == nil || atk.Life <= 0 {
		return nil
	}
	atkAura := teamAura(atkSide)
	defAura := teamAura(defSide)
	dmg := unitAtt(atk, atkAura)
	trample := hasTrample(atk.Effect) || atkAura.trample
	var events []models.DuelEvent
	hitIDs := []int{atk.ID}

	if !trample {
		di := frontIndex(defSide.Grid, col)
		if di < 0 {
			dealt := hitFace(defSide, dmg)
			return []models.DuelEvent{faceEvent(col, seat, dealt, atk)}
		}
		d := defSide.Grid[di]
		applyDmg(d, dmg, defAura.life)
		applyDmg(atk, unitAtt(d, defAura), atkAura.life)
		events = append(events, tradeEvent(col, atk, d))
		return events
	}

	// 践踏：先沿列吃伤害算出溢出，再统一吃反击（同时结算，溢出必定打脸）
	remaining := dmg
	var hit []*models.DuelUnit
	for _, di := range []int{col, col + 3, col + 6} {
		if remaining <= 0 {
			break
		}
		d := defSide.Grid[di]
		if d == nil || d.Life <= 0 {
			continue
		}
		hit = append(hit, d)
		hitIDs = append(hitIDs, d.ID)
		remaining = applyDmg(d, remaining, defAura.life)
		events = append(events, tradeEvent(col, atk, d))
	}
	faceDmg := 0
	if remaining > 0 {
		faceDmg = hitFace(defSide, remaining)
	}
	for _, d := range hit {
		// 被撞到的单位仍反击（即使自己已死，按同时结算）
		applyDmg(atk, unitAtt(d, defAura), atkAura.life)
	}
	if faceDmg > 0 {
		ev := faceEvent(col, seat, faceDmg, atk)
		ev.HitIDs = append([]int{}, hitIDs...)
		events = append(events, ev)
	}
	if len(events) == 0 {
		dealt := hitFace(defSide, dmg)
		return []models.DuelEvent{faceEvent(col, seat, dealt, atk)}
	}
	return events
}

func strikeUnit(atk *models.DuelUnit, atkSide, defSide *models.DuelFighter, col, seat int) []models.DuelEvent {
	times := 1
	if hasDoubleStrike(atk.Effect) {
		times = 2
	}
	var events []models.DuelEvent
	for i := 0; i < times; i++ {
		if atk == nil || atk.Life <= 0 {
			break
		}
		events = append(events, oneStrike(atk, atkSide, defSide, col, seat)...)
		clearDead(atkSide)
		clearDead(defSide)
	}
	return events
}

// resolveClash 按行结算：前排 0-2 → 中排 3-5 → 后排 6-8。
// 同一格双方都有则各自进攻一次；单方则打对方列。支持护甲 / 践踏 / 连击 / 光环。
// 前排践踏先结算时若已打死后排，后排轮到出手时跳过（不能再攻）。
func resolveClash(p1, p2 *models.DuelFighter) []models.DuelEvent {
	ensureGrid(p1)
	ensureGrid(p2)
	var events []models.DuelEvent
	for di := 0; di < gridN; di++ {
		col := di % 3
		a := aliveAt(p1, di)
		b := aliveAt(p2, di)
		if a == nil && b == nil {
			clearDead(p1)
			clearDead(p2)
			continue
		}
		if a != nil && b != nil {
			// 同时互攻：先结算伤害快照，再应用（避免顺序优势）
			events = append(events, resolveBothPresent(a, b, p1, p2, col)...)
		} else if a != nil {
			events = append(events, strikeUnit(a, p1, p2, col, 1)...)
		} else {
			events = append(events, strikeUnit(b, p2, p1, col, 2)...)
		}
		clearDead(p1)
		clearDead(p2)
	}
	clearFresh(p1)
	clearFresh(p2)
	return events
}

// resolveBothPresent 同格对撞：同时结算伤害；践踏溢出打后方/英雄；任一方连击则多打一轮。
func resolveBothPresent(a, b *models.DuelUnit, p1, p2 *models.DuelFighter, col int) []models.DuelEvent {
	var events []models.DuelEvent
	times := 1
	if hasDoubleStrike(a.Effect) || hasDoubleStrike(b.Effect) {
		times = 2
	}
	aid, bid := a.ID, b.ID
	for t := 0; t < times; t++ {
		a = findAlive(p1, aid)
		b = findAlive(p2, bid)
		if a == nil && b == nil {
			break
		}
		if a != nil && b != nil {
			events = append(events, simultaneousTrade(a, b, p1, p2, col)...)
		} else if a != nil {
			events = append(events, oneStrike(a, p1, p2, col, 1)...)
		} else {
			events = append(events, oneStrike(b, p2, p1, col, 2)...)
		}
		clearDead(p1)
		clearDead(p2)
	}
	return events
}

func findAlive(f *models.DuelFighter, id int) *models.DuelUnit {
	for _, g := range f.Grid {
		if g != nil && g.ID == id && g.Life > 0 {
			return g
		}
	}
	return nil
}

func simultaneousTrade(a, b *models.DuelUnit, p1, p2 *models.DuelFighter, col int) []models.DuelEvent {
	aAura := teamAura(p1)
	bAura := teamAura(p2)
	aDmg := unitAtt(a, aAura)
	bDmg := unitAtt(b, bAura)
	aTramp := hasTrample(a.Effect) || aAura.trample
	bTramp := hasTrample(b.Effect) || bAura.trample

	aOver := applyDmg(b, aDmg, bAura.life)
	bOver := applyDmg(a, bDmg, aAura.life)
	events := []models.DuelEvent{tradeEvent(col, a, b)}

	// 践踏溢出与互撞同时生效，不要求攻击方存活
	if aTramp && aOver > 0 {
		events = append(events, trampleRest(a, p2, col, 1, aOver, bAura)...)
	}
	if bTramp && bOver > 0 {
		events = append(events, trampleRest(b, p1, col, 2, bOver, aAura)...)
	}
	return events
}

func trampleRest(atk *models.DuelUnit, defSide *models.DuelFighter, col, seat, remaining int, defAura auraBonus) []models.DuelEvent {
	var events []models.DuelEvent
	for _, di := range []int{col, col + 3, col + 6} {
		if remaining <= 0 {
			break
		}
		d := defSide.Grid[di]
		if d == nil || d.Life <= 0 {
			continue
		}
		remaining = applyDmg(d, remaining, defAura.life)
		events = append(events, tradeEvent(col, atk, d))
	}
	if remaining > 0 {
		dealt := hitFace(defSide, remaining)
		events = append(events, faceEvent(col, seat, dealt, atk))
	}
	return events
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
