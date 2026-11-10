package duel

import (
	"regexp"
	"strconv"
	"strings"

	"go_project/models"
)

var (
	reArmor   = regexp.MustCompile(`护甲\s*(\d+)`)
	reAuraAtt = regexp.MustCompile(`群体友军攻击\+(\d+)`)
	reAuraLife = regexp.MustCompile(`生命\+(\d+)`)
)

func parseArmor(effect string) int {
	m := reArmor.FindStringSubmatch(effect)
	if len(m) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func hasKeyword(effect, kw string) bool {
	return strings.Contains(effect, kw)
}

func hasTrample(effect string) bool {
	return hasKeyword(effect, "践踏")
}

func hasDoubleStrike(effect string) bool {
	return hasKeyword(effect, "连击")
}

type auraBonus struct {
	att     int
	life    int
	trample bool
}

func teamAura(f *models.DuelFighter) auraBonus {
	var a auraBonus
	if f == nil {
		return a
	}
	for _, u := range f.Grid {
		if u == nil || u.Life <= 0 {
			continue
		}
		if m := reAuraAtt.FindStringSubmatch(u.Effect); len(m) >= 2 {
			n, _ := strconv.Atoi(m[1])
			a.att += n
		}
		if m := reAuraLife.FindStringSubmatch(u.Effect); len(m) >= 2 {
			n, _ := strconv.Atoi(m[1])
			a.life += n
		}
		if hasKeyword(u.Effect, "获得践踏") {
			a.trample = true
		}
	}
	return a
}

func unitAtt(u *models.DuelUnit, aura auraBonus) int {
	if u == nil {
		return 0
	}
	return u.Att + aura.att
}

// applyDmg 护甲抵消后扣血。lifeBonus 为光环生命。返回溢出伤害。
func applyDmg(u *models.DuelUnit, dmg, lifeBonus int) int {
	if u == nil || dmg <= 0 {
		return dmg
	}
	armor := parseArmor(u.Effect)
	if dmg <= armor {
		return 0
	}
	dmg -= armor
	eff := u.Life + lifeBonus
	if dmg >= eff {
		overflow := dmg - eff
		u.Life = 0
		return overflow
	}
	u.Life = eff - dmg - lifeBonus
	return 0
}
