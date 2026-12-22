package world

import (
	"fmt"
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// GM「给宠物」清单里的「79满状态玛蕾菲雅」：79 级、喂满灵石（成长率四项 50）、主人是自己，能被 /pettrans 与精灵王的宠物转生认作合格的玛蕾菲雅。
func TestGMFullMarefia(t *testing.T) {
	w, db, _ := setup(t)
	w.GMs = map[string]bool{"gmmare": true}
	gm := newChar(t, db, "gmmare", 1000, 47, 82)
	cl := &gmClient{account: "gmmare"}
	w.Enter(gm, cl)
	id := int(gm.ID)
	w.Do(func() {})
	cl.take()
	run := func(text string) string {
		w.GmCommand(id, text)
		w.Do(func() {})
		m, ok := find[*proto.ChatMsg](cl.take())
		if !ok {
			t.Fatalf("%s 没有回应", text)
		}
		return m.Text
	}
	pet := func(slot int) *Pet {
		var p *Pet
		w.Do(func() { p = w.players[id].pets.Pets[slot] })
		return p
	}
	clear := func() {
		w.Do(func() {
			p := w.players[id]
			for i := range p.pets.Pets {
				p.pets.Pets[i] = nil
			}
			p.pets.Ride = -1
		})
	}

	// 清单最前面有两个专用选项
	w.GmListReq(id, "enemy")
	w.Do(func() {})
	list, ok := find[*proto.GmList](cl.take())
	if !ok {
		t.Fatal("没有敌人清单")
	}
	if len(list.Entries) < 2 || list.Entries[0].ID != 0 || list.Entries[0].Name != "79满状态玛蕾菲雅" ||
		list.Entries[1].ID != 5 || list.Entries[1].Name != "79满状态一代玛蕾菲雅" {
		t.Errorf("敌人清单最前面应是两个 79满状态玛蕾菲雅：%+v", list.Entries[:min(3, len(list.Entries))])
	}
	w.GmDetailReq(id, "enemy", 0)
	w.Do(func() {})
	if d, ok := find[*proto.GmDetail](cl.take()); !ok || len(d.Lines) == 0 || !strings.Contains(d.Lines[0], "79满状态玛蕾菲雅") || d.Image == 0 {
		t.Errorf("专用选项应有详情：%+v", d)
	}

	for _, c := range []struct {
		id, temp int
		name     string
	}{{0, transPetRebl2, "79满状态玛蕾菲雅"}, {5, transPetRebel, "79满状态一代玛蕾菲雅"}} {
		clear()
		// 等级参数填了也不看
		r := run(fmt.Sprintf("/pet %d 1", c.id))
		if !strings.Contains(r, "得到 "+c.name) || !strings.Contains(r, "79 级") {
			t.Fatalf("/pet %d：%s", c.id, r)
		}
		p := pet(0)
		if p == nil {
			t.Fatalf("/pet %d 没有给宠物", c.id)
		}
		if p.TempNo != c.temp || p.Level != 79 || p.LimitLevel != 79 || p.Owner != gm.ID || p.Exp != 0 {
			t.Errorf("/pet %d：模板 %d 等级 %d 上限 %d 主人 %d 经验 %d", c.id, p.TempNo, p.Level, p.LimitLevel, p.Owner, p.Exp)
		}
		if p.Alloc != [4]int{50, 50, 50, 50} {
			t.Errorf("/pet %d：成长率应是喂满灵石后的 50/50/50/50，得到 %v", c.id, p.Alloc)
		}
		// 1 级的体腕耐敏是出生时满档 27 的，喂灵石不改当时的数值：每项在 20×(27+0)..20×(27+10) 之间
		if p.Born != nil {
			for _, b := range p.Born {
				if b < 20*27 || b > 20*37 {
					t.Errorf("/pet %d：1 级体腕耐敏应是出生满档 27 的 %v", c.id, p.Born)
				}
			}
		}
		if p.HP <= 0 || p.HP != w.petMaxHP(p) {
			t.Errorf("/pet %d：HP 应是满的 %d/%d", c.id, p.HP, w.petMaxHP(p))
		}
		if p.Born == nil || p.Level != 79 || p.Vital <= p.Born[0] {
			t.Errorf("/pet %d：应从 1 级照升级长到 79 级", c.id)
		}
		t.Logf("%s：模板 %d 等级 %d 上限 %d 成长 %v 档次 %d 体腕耐敏 %d/%d/%d/%d HP %d 忠诚变动 %d",
			c.name, p.TempNo, p.Level, p.LimitLevel, p.Alloc, p.Rank, p.Vital, p.Str, p.Tgh, p.Dex, p.HP, p.VariableAI)

		// 精灵王认的那只
		var m0, m1 *Pet
		var chk bool
		w.Do(func() {
			e := w.players[id]
			m0, m1 = w.marefia(e, 0), w.marefia(e, 1)
			chk = w.petTransCheck(e)
		})
		if m0 != p {
			t.Errorf("/pet %d：一转应认这只玛蕾菲雅", c.id)
		}
		if c.temp == transPetRebl2 && m1 != p {
			t.Errorf("二转应认二代玛蕾菲雅")
		}
		if c.temp == transPetRebel && m1 != nil {
			t.Errorf("二转不应认一代玛蕾菲雅")
		}
		if !chk {
			// petTransCheck 还要人物 80 级与事件 4/69/70，这里只确认不是因为玛蕾菲雅不合格
			w.Do(func() {
				e := w.players[id]
				n := 0
				for _, q := range e.pets.Pets {
					if q != nil && (q.TempNo == transPetRebel || q.TempNo == transPetRebl2) {
						n++
						if q.Level > 79 {
							t.Errorf("玛蕾菲雅超过 79 级会被当作非法")
						}
					}
				}
				if n != 1 {
					t.Errorf("身上应只有一只玛蕾菲雅，有 %d", n)
				}
			})
		}

		// GM /pettrans 用身上的这只
		var slot int
		target := enemyPet(t, w, 1, 100, gm.ID)
		target.Level = 100
		w.Do(func() { slot = w.addPet(w.players[id], target) })
		r = run(fmt.Sprintf("/pettrans %d", slot))
		if !strings.Contains(r, "转生为 1 转") || !strings.Contains(r, "保留") || !strings.Contains(r, "[50 50 50 50]") {
			t.Errorf("/pet %d 之后 /pettrans 应用身上的喂满灵石玛蕾菲雅：%s", c.id, r)
		}
	}

	// 二代玛蕾菲雅也能用于二转
	clear()
	run("/pet 0")
	var slot int
	target := enemyPet(t, w, 1, 100, gm.ID)
	target.Level, target.Trans = 100, 1
	w.Do(func() { slot = w.addPet(w.players[id], target) })
	if r := run(fmt.Sprintf("/pettrans %d", slot)); !strings.Contains(r, "转生为 2 转") || !strings.Contains(r, "保留") {
		t.Errorf("二代 79满状态玛蕾菲雅应能用于二转：%s", r)
	}

	// 普通给宠物不变：玛蕾菲雅照旧是 1 级、上限 10、成长率随机（23..27）
	clear()
	if r := run("/pet 1479"); !strings.Contains(r, "1 级") {
		t.Errorf("/pet 1479 应照旧给 1 级：%s", r)
	}
	if p := pet(0); p == nil || p.Level != 1 || p.LimitLevel != 10 {
		t.Errorf("/pet 1479 应照旧：%+v", p)
	} else {
		for _, a := range p.Alloc {
			if a < 23 || a > 27 {
				t.Errorf("/pet 1479 成长率应照旧随机：%v", p.Alloc)
			}
		}
	}
	if r := run("/pet 6"); !strings.Contains(r, "没有编号 6") {
		t.Errorf("没用到的编号不应给宠物：%s", r)
	}
}
