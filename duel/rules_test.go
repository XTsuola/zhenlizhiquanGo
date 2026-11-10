package duel

import (
	"testing"

	"go_project/models"
)

func TestDeckSizeAndSeparateHand(t *testing.T) {
	next := 1
	f := newFighter("u", "甲", "renzu", factions[0].Data, &next)
	if len(f.Hand) != startHand {
		t.Fatalf("hand %d", len(f.Hand))
	}
	if len(f.Hand)+len(f.Deck) != 20 {
		t.Fatalf("deck total %d", len(f.Hand)+len(f.Deck))
	}
	f.Hand[0].Name = "改名"
	for _, c := range f.Deck {
		if c.Name == "改名" {
			t.Fatal("hand aliases deck")
		}
	}
	if next != 21 {
		t.Fatalf("next id %d", next)
	}
}

func TestBeginTurn(t *testing.T) {
	f := models.DuelFighter{
		MaxMana: 1,
		Hand:    []models.DuelUnit{{ID: 1, Name: "士兵"}},
		Deck:    []models.DuelUnit{{ID: 2, Name: "战士"}},
	}
	if beginTurn(&f) {
		t.Fatal("first action should not draw")
	}
	if f.Mana != 2 || f.MaxMana != 2 || len(f.Hand) != 1 {
		t.Fatalf("first %+v", f)
	}
	if !beginTurn(&f) {
		t.Fatal("second action should draw")
	}
	if f.Mana != 3 || f.MaxMana != 3 || len(f.Hand) != 2 || len(f.Deck) != 0 {
		t.Fatalf("second %+v", f)
	}
}

func TestPlaceCard(t *testing.T) {
	f := models.DuelFighter{
		Mana: 2,
		Hand: []models.DuelUnit{{ID: 7, Cost: 2, Name: "士兵", Att: 2, Life: 2}},
		Grid: make([]*models.DuelUnit, gridN),
	}
	if _, err := placeCard(&f, 7, 0); err != nil {
		t.Fatal(err)
	}
	if f.Mana != 0 || f.Grid[0] == nil || !f.Grid[0].Fresh || f.Grid[0].Name != "士兵" || len(f.Hand) != 0 {
		t.Fatalf("%+v", f)
	}
	f.Mana = 2
	f.Hand = []models.DuelUnit{{ID: 8, Cost: 2, Name: "战士", Att: 3, Life: 1}}
	if _, err := placeCard(&f, 8, 0); err == nil {
		t.Fatal("occupied slot should fail")
	}
	f.Mana = 1
	if _, err := placeCard(&f, 8, 1); err == nil {
		t.Fatal("low mana should fail")
	}
	if len(f.Hand) != 1 {
		t.Fatal("failed place removed the card")
	}
}

func TestRecallFreshCard(t *testing.T) {
	f := models.DuelFighter{
		Mana:    0,
		MaxMana: 2,
		Hand:    nil,
		Grid:    make([]*models.DuelUnit, gridN),
	}
	f.Grid[0] = &models.DuelUnit{ID: 7, Cost: 2, Name: "士兵", Att: 2, Life: 2, Fresh: true}
	f.Grid[1] = &models.DuelUnit{ID: 9, Cost: 3, Name: "骑兵", Att: 4, Life: 4, Fresh: false}
	if _, err := recallCard(&f, 0); err != nil {
		t.Fatal(err)
	}
	if f.Mana != 2 || f.Grid[0] != nil || len(f.Hand) != 1 || f.Hand[0].Fresh {
		t.Fatalf("recall fresh %+v", f)
	}
	if _, err := recallCard(&f, 1); err == nil {
		t.Fatal("old unit should not recall")
	}
}

func TestClashIsSimultaneous(t *testing.T) {
	p1 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[0] = &models.DuelUnit{ID: 1, Name: "士兵", Att: 2, Life: 2}
	p2.Grid[0] = &models.DuelUnit{ID: 2, Name: "魔兵", Att: 3, Life: 1}
	events := resolveClash(&p1, &p2)
	if len(events) != 1 || events[0].Kind != "trade" {
		t.Fatalf("events %+v", events)
	}
	if p1.Grid[0] != nil || p2.Grid[0] != nil {
		t.Fatal("both units should die")
	}

	p1 = models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 = models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[6] = &models.DuelUnit{ID: 3, Name: "城堡", Att: 4, Life: 11}
	p2.Grid[1] = &models.DuelUnit{ID: 4, Name: "魔爪", Att: 5, Life: 1}
	events = resolveClash(&p1, &p2)
	if p2.HP != 26 || p1.HP != 25 || len(events) != 2 {
		t.Fatalf("both columns should hit hp=%d/%d events=%+v", p1.HP, p2.HP, events)
	}
	if p1.Grid[6] == nil || p2.Grid[1] == nil {
		t.Fatal("face units should stay")
	}
}

func TestClashFrontAndBackBothAttack(t *testing.T) {
	p1 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[0] = &models.DuelUnit{ID: 1, Name: "士兵", Att: 2, Life: 2}
	p1.Grid[6] = &models.DuelUnit{ID: 2, Name: "城堡", Att: 11, Life: 11}
	events := resolveClash(&p1, &p2)
	if len(events) != 2 || events[0].Kind != "face" || events[1].Kind != "face" {
		t.Fatalf("front and back should both face: %+v", events)
	}
	if events[0].AtkName != "士兵" || events[1].AtkName != "城堡" {
		t.Fatalf("row order front then back: %+v", events)
	}
	if p2.HP != 17 {
		t.Fatalf("hero hp=%d want 17", p2.HP)
	}

	p1 = models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 = models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[0] = &models.DuelUnit{ID: 3, Name: "士兵", Att: 2, Life: 2}
	p1.Grid[6] = &models.DuelUnit{ID: 4, Name: "战士", Att: 3, Life: 1}
	p2.Grid[0] = &models.DuelUnit{ID: 5, Name: "魔兵", Att: 3, Life: 3}
	events = resolveClash(&p1, &p2)
	// 前排互撞后魔兵剩 1 血；后排战士再撞魔兵，双方都死
	if p2.Grid[0] != nil || p1.Grid[0] != nil || p1.Grid[6] != nil {
		t.Fatalf("back should finish the front: p1=%+v p2=%+v events=%+v", p1.Grid, p2.Grid, events)
	}
	if len(events) != 2 || events[0].Kind != "trade" || events[1].Kind != "trade" {
		t.Fatalf("want two trades %+v", events)
	}
}

func TestClashRowOrderLeftToRight(t *testing.T) {
	p1 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[2] = &models.DuelUnit{ID: 1, Name: "右前", Att: 1, Life: 1}
	p1.Grid[0] = &models.DuelUnit{ID: 2, Name: "左前", Att: 1, Life: 1}
	p1.Grid[4] = &models.DuelUnit{ID: 3, Name: "中中", Att: 1, Life: 1}
	events := resolveClash(&p1, &p2)
	if len(events) != 3 {
		t.Fatalf("events %+v", events)
	}
	if events[0].AtkName != "左前" || events[1].AtkName != "右前" || events[2].AtkName != "中中" {
		t.Fatalf("want 0→2 then mid row: %+v", events)
	}
}

func TestArmorReducesDamage(t *testing.T) {
	p1 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[0] = &models.DuelUnit{ID: 1, Name: "士兵", Att: 2, Life: 2}
	p2.Grid[0] = &models.DuelUnit{ID: 2, Name: "城堡", Att: 1, Life: 5, Effect: "护甲1"}
	resolveClash(&p1, &p2)
	if p2.Grid[0] == nil || p2.Grid[0].Life != 4 {
		t.Fatalf("armor should block 1, life=%v", p2.Grid[0])
	}
}

func TestTrampleOverflowToFace(t *testing.T) {
	p1 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[0] = &models.DuelUnit{ID: 1, Name: "魔刃", Att: 8, Life: 5, Effect: "践踏"}
	p2.Grid[0] = &models.DuelUnit{ID: 2, Name: "士兵", Att: 1, Life: 2}
	events := resolveClash(&p1, &p2)
	if p2.Grid[0] != nil {
		t.Fatal("blocker should die")
	}
	if p2.HP != 24 {
		t.Fatalf("trample overflow hp=%d want 24 events=%+v", p2.HP, events)
	}
}

func TestTrampleOverflowEvenIfAttackerDies(t *testing.T) {
	// 7/1 践踏 vs 1/3：打死挡位后余 4 打脸；自己虽被反击打死，溢出仍生效
	p1 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[0] = &models.DuelUnit{ID: 1, Name: "践踏者", Att: 7, Life: 1, Effect: "践踏"}
	p2.Grid[0] = &models.DuelUnit{ID: 2, Name: "挡板", Att: 1, Life: 3}
	events := resolveClash(&p1, &p2)
	if p2.Grid[0] != nil {
		t.Fatal("blocker should die")
	}
	if p1.Grid[0] != nil {
		t.Fatal("trampler should die to retaliation")
	}
	if p2.HP != 26 {
		t.Fatalf("overflow 4 to face, hp=%d want 26 events=%+v", p2.HP, events)
	}
}

func TestTrampleKillsRearBeforeItsTurn(t *testing.T) {
	// 前排践踏先出手打死对方中排后，中排不能再打脸
	p1 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p2 := models.DuelFighter{HP: 30, Grid: make([]*models.DuelUnit, gridN)}
	p1.Grid[0] = &models.DuelUnit{ID: 1, Name: "践踏者", Att: 8, Life: 5, Effect: "践踏"}
	p2.Grid[0] = &models.DuelUnit{ID: 2, Name: "前挡", Att: 1, Life: 2}
	p2.Grid[3] = &models.DuelUnit{ID: 3, Name: "中排炮", Att: 10, Life: 3}
	events := resolveClash(&p1, &p2)
	if p2.Grid[0] != nil || p2.Grid[3] != nil {
		t.Fatalf("front+mid should die: front=%v mid=%v", p2.Grid[0], p2.Grid[3])
	}
	if p1.HP != 30 {
		t.Fatalf("dead mid must not attack, p1.hp=%d want 30 events=%+v", p1.HP, events)
	}
	// 8 - 2 - 3 = 3 打脸
	if p2.HP != 27 {
		t.Fatalf("trample overflow hp=%d want 27 events=%+v", p2.HP, events)
	}
}
