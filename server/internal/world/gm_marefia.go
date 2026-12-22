package world

import (
	"fmt"

	"sa/server/internal/battle"
	"sa/server/internal/data"
)

// GM「给宠物」清单里的专用选项：直接给一只 79 级、喂满灵石（灵石项链）的玛蕾菲雅，用来做宠物转生。
// ID 是清单里用的编号，借用 enemy1.txt 没用到的敌人编号（0、5）；哪天资料里真有了这个编号，就照那个敌人处理，不覆盖它。
//   - 二代玛蕾菲雅（敌人 2547，模板 401）：宠物一转、二转都认它
//   - 一代玛蕾菲雅（敌人 1479，模板 718）：只有宠物一转认它
type gmSpecialPet struct {
	ID, Enemy int
	Name      string
}

var gmSpecialPets = []gmSpecialPet{
	{ID: 0, Enemy: 2547, Name: "79满状态玛蕾菲雅"},
	{ID: 5, Enemy: 1479, Name: "79满状态一代玛蕾菲雅"},
}

// gmMarefiaMaxLimit 是玛蕾菲雅最后能提到的等级上限（pettalk 里的 LimitLevel:79）。
const gmMarefiaMaxLimit = 79

// gmMarefiaStoneMax 是喂灵石项链后每项成长率能到的最高值（原版 item/item_event.c ITEM_useOtherEditBase 的 maxnums=50）。
const gmMarefiaStoneMax = 50

// gmFullMarefia 生成一只 79 级、喂满灵石的玛蕾菲雅，主人是 owner：
//   - 照任务给玛蕾菲雅的方式（ENEMY_createPetFromEnemyIndex）在 1 级生成，成长率四项都取生成时的最大值（模板 25 + 2 = 27，即满档），
//     1 级的体腕耐敏按同样的公式用满档成长率重算；
//   - 喂满灵石：对 74 级以下的玛蕾菲雅（718 / 401）用镶了灵石的项链（ITEM_useOtherEditBase），项链上的攻 / 防 / 敏 / 体修正加到
//     腕力 / 耐久力 / 速度 / 体力成长率上，每项最高 50、最低 0；只改成长率，当时的体腕耐敏不变，档次也不变。
//     这里照 1 级时就把四项都喂到 50 处理，之后每升一级都按 50 的成长率长；
//   - 等级上限直接设成 79（正常要带着它一段段说话才提到 79），再照升级的方式（CHAR_PetLevelUp）一级级长到 79 级，经验为本级起点 0；
//   - HP 补满。
func (w *World) gmFullMarefia(en *data.Enemy, owner int64) *Pet {
	t := w.game.Battle.Temps[en.TempNo]
	f := battle.NewEnemy(battle.EnemySpec{Enemy: en, Temp: t, Level: 1}, battle.EnemySlot(0), w.game.Battle.Skills, w.rnd)
	p := petFromFighter(f, owner)
	p.GetLevel = 0 // 同任务给的宠物
	// 生成时随机加的 10 点不记在成长率里，从 1 级的体腕耐敏里还原出来，换成满档成长率后照样加上
	grow := float64(t.InitNum)
	stats := [4]int{p.Vital, p.Str, p.Tgh, p.Dex}
	for i := range p.Alloc {
		extra := 0
		if grow > 0 {
			extra = int(float64(stats[i])/grow+0.5) - p.Alloc[i]
		}
		p.Alloc[i] = t.Base[i] + 2
		stats[i] = int(grow * float64(p.Alloc[i]+extra))
	}
	p.Vital, p.Str, p.Tgh, p.Dex = stats[0], stats[1], stats[2], stats[3]
	p.Born = &[4]int{p.Vital, p.Str, p.Tgh, p.Dex}
	for i := range p.Alloc { // 1 级时喂满灵石：成长率提到 50，1 级的体腕耐敏（Born）不变
		p.Alloc[i] = gmMarefiaStoneMax
	}
	p.LimitLevel = gmMarefiaMaxLimit
	p.Exp = 0
	for p.Level < gmMarefiaMaxLimit && p.Level < petMaxLevel(p) {
		p.Level++
		w.petLevelUp(p)
		p.addVariableAI(battle.AIFixPetLevelUp)
	}
	p.HP = w.petMaxHP(p)
	return p
}

// gmGiveSpecialPet 是 /pet 选了 gmSpecialPets 里的编号：给一只 79 级喂满灵石的玛蕾菲雅（等级参数不用填，填了也不看）。
func (w *World) gmGiveSpecialPet(e *entity, sp gmSpecialPet, reply func(string, ...any)) {
	en := w.game.Battle.Enemies[sp.Enemy]
	if en == nil || w.game.Battle.Temps[en.TempNo] == nil {
		reply("找不到玛蕾菲雅的资料")
		return
	}
	p := w.gmFullMarefia(en, e.char.ID)
	slot := w.addPet(e, p)
	if slot < 0 {
		reply("宠物栏满了")
		return
	}
	w.petsChanged(e)
	reply("得到 %s（%s，%d 级，成长率 体%d 腕%d 耐%d 敏%d（喂满灵石），等级上限 %d，第 %d 格）",
		sp.Name, p.Name, p.Level, p.Alloc[0], p.Alloc[1], p.Alloc[2], p.Alloc[3], p.LimitLevel, slot+1)
}

// gmSpecialPetDetail 是 GM 清单里停在专用选项上时的详情；不是专用选项或编号已被真的敌人占用时返回 nil。
func (w *World) gmSpecialPetDetail(id int) ([]string, int) {
	if w.game.Battle.Enemies[id] != nil {
		return nil, 0
	}
	for _, sp := range gmSpecialPets {
		en := w.game.Battle.Enemies[sp.Enemy]
		if sp.ID != id || en == nil {
			continue
		}
		t := w.game.Battle.Temps[en.TempNo]
		if t == nil {
			continue
		}
		gen, use := "二代", "宠物一转、二转都能用"
		if t.TempNo == transPetRebel {
			gen, use = "一代", "只有宠物一转能用（二转只认二代）"
		}
		return []string{
			fmt.Sprintf("%s（编号 %d）", sp.Name, sp.ID),
			fmt.Sprintf("%s玛蕾菲雅：敌人 %d，模板 %d", gen, sp.Enemy, t.TempNo),
			fmt.Sprintf("79 级，等级上限 %d，HP 满", gmMarefiaMaxLimit),
			fmt.Sprintf("成长率 体%d 腕%d 耐%d 敏%d（1 级时喂满灵石项链，每项最高 %d；出生时满档各 %d）", gmMarefiaStoneMax, gmMarefiaStoneMax, gmMarefiaStoneMax, gmMarefiaStoneMax, gmMarefiaStoneMax, t.Base[0]+2),
			use,
			"给的时候不用填等级",
		}, t.Image
	}
	return nil, 0
}
