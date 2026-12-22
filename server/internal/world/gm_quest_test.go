package world

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// GM 任务列表（/quest）与一键完成常用主线（/mainquest）。

func questStates(w *World, e *entity, name string) []string {
	var out []string
	for _, q := range w.questLog(e) {
		if q.Name == name {
			out = append(out, q.State)
		}
	}
	return out
}

func TestGMQuestList(t *testing.T) {
	w, db, g := setup(t)
	w.GMs = map[string]bool{"qgm": true}
	c := newChar(t, db, "qgm", 1000, 47, 82)
	cl := &gmClient{account: "qgm"}
	w.Enter(c, cl)
	w.Do(func() {})
	menu, ok := find[*proto.GmMenu](cl.take())
	if !ok {
		t.Fatal("GM 应收到选单")
	}
	var hasQuest, hasMain, hasEvent bool
	for _, it := range menu.Items {
		switch it.Cmd {
		case "/quest":
			hasQuest = it.Group == "其他" && len(it.Kinds) == 2 && it.Kinds[0] == "quest"
		case "/mainquest":
			hasMain = it.Group == "其他"
		case "/event":
			hasEvent = true
		}
	}
	if !hasQuest || !hasMain || !hasEvent {
		t.Fatalf("选单应有任务列表、一键完成常用主线，并保留任务旗标：quest=%v main=%v event=%v", hasQuest, hasMain, hasEvent)
	}
	w.GmListReq(int(c.ID), "quest")
	list, ok := find[*proto.GmList](cl.take())
	if !ok || list.Kind != "quest" || len(list.Entries) != len(gmQuests) {
		t.Fatalf("应回任务列表：%+v", list)
	}
	// 每一项的名字都要是 jobdaily.txt 里的任务名，编号是这个任务的事件编号
	names := map[string]bool{}
	for _, j := range g.Quests {
		names[j.Name] = true
	}
	seen := map[int]bool{}
	for _, en := range list.Entries {
		if !names[en.Name] {
			t.Errorf("任务列表里的「%s」不在 jobdaily.txt 里", en.Name)
		}
		if seen[en.ID] {
			t.Errorf("任务列表编号 %d 重复", en.ID)
		}
		seen[en.ID] = true
		q := gmQuestByID(en.ID)
		if q == nil || !slices.Contains(q.Flags, en.ID) {
			t.Errorf("任务列表编号 %d「%s」不是这个任务的事件编号", en.ID, en.Name)
		}
	}
	for _, id := range gmMainQuests {
		if gmQuestByID(id) == nil {
			t.Errorf("常用主线 %d 不在任务列表里", id)
		}
	}
}

func TestGMQuestSet(t *testing.T) {
	w, db, _ := setup(t)
	w.GMs = map[string]bool{"qgm": true}
	c := newChar(t, db, "qgm", 1000, 47, 82)
	cl := &gmClient{account: "qgm"}
	w.Enter(c, cl)
	w.Do(func() {})
	id := int(c.ID)
	var p *entity
	w.Do(func() { p = w.players[id] })
	reply := func(cmd string) string {
		cl.take()
		w.GmCommand(id, cmd)
		var out []string
		for _, m := range cl.take() {
			if cm, ok := m.(*proto.ChatMsg); ok && cm.From == "GM" {
				out = append(out, cm.Text)
			}
		}
		return strings.Join(out, "\n")
	}
	flags := func() (string, string) {
		var a, b string
		w.Do(func() { a, b = p.char.EndEvents, p.char.NowEvents })
		return a, b
	}
	for i := range gmQuests {
		q := &gmQuests[i]
		w.Do(func() { p.char.EndEvents, p.char.NowEvents = "", "" })
		// 进行中
		if len(q.Start) > 0 {
			reply(fmt.Sprintf("/quest %d now", q.ID))
			var st []string
			w.Do(func() { st = questStates(w, p, q.Name) })
			if !slices.Contains(st, "进行中") {
				end, now := flags()
				t.Errorf("「%s」设成进行中后任务日志应列出进行中：%v（end=%s now=%s）", q.Name, st, end, now)
			}
		}
		// 完成
		reply(fmt.Sprintf("/quest %d done", q.ID))
		var st []string
		w.Do(func() { st = questStates(w, p, q.Name) })
		if !slices.Contains(st, "已完成") || slices.Contains(st, "进行中") {
			end, now := flags()
			t.Errorf("「%s」设成完成后任务日志应只列出已完成：%v（end=%s now=%s）", q.Name, st, end, now)
		}
		for _, ev := range q.Flags {
			if slices.Contains(q.Keep, ev) {
				continue
			}
			var now bool
			w.Do(func() { now = p.eventNow(ev) })
			if now {
				t.Errorf("「%s」完成后事件 %d 不应还是进行中", q.Name, ev)
			}
		}
		// 清除
		reply(fmt.Sprintf("/quest %d clear", q.ID))
		w.Do(func() { st = questStates(w, p, q.Name) })
		end, now := flags()
		if len(st) != 0 || end != "" || now != "" {
			t.Errorf("「%s」清除后不应留下旗标：%v end=%s now=%s", q.Name, st, end, now)
		}
	}
	// 阶段事件编号也对得上任务：69 是精灵王任务的阶段
	w.Do(func() { p.char.EndEvents, p.char.NowEvents = "", "" })
	if s := reply("/quest 69 done"); !strings.Contains(s, "精灵王任务") {
		t.Errorf("/quest 69 应设精灵王任务：%s", s)
	}
	w.Do(func() {
		for _, ev := range []int{69, 70, 71, 72} {
			if !p.eventDone(ev) {
				t.Errorf("精灵王任务完成后事件 %d 应做完", ev)
			}
		}
	})
	// 原来 /event 手填编号照旧
	w.Do(func() { p.char.EndEvents, p.char.NowEvents = "", "" })
	reply("/event 7 now")
	w.Do(func() {
		if !p.eventNow(7) {
			t.Error("/event 7 now 应照旧")
		}
	})
	for _, bad := range []string{"/quest", "/quest abc", "/quest 4 maybe", "/quest 9999 done"} {
		if s := reply(bad); strings.Contains(s, "设为") {
			t.Errorf("%s 不应执行：%s", bad, s)
		}
	}
}

func TestGMMainQuest(t *testing.T) {
	w, db, _ := setup(t)
	w.GMs = map[string]bool{"qgm": true}
	c := newChar(t, db, "qgm", 1000, 47, 82)
	cl := &gmClient{account: "qgm"}
	w.Enter(c, cl)
	pc := newChar(t, db, "qplayer", 1000, 47, 82)
	pcl := &gmClient{account: "qplayer"}
	w.Enter(pc, pcl)
	w.Do(func() {})
	id := int(c.ID)
	var p *entity
	w.Do(func() { p = w.players[id] })
	// 先接了几个任务，完成后进行中要清掉
	w.GmCommand(id, "/quest 4 now")
	w.GmCommand(id, "/quest 42 now")
	w.GmCommand(id, "/quest 176 now")
	w.GmCommand(id, "/mainquest")
	w.Do(func() {
		for _, ev := range []int{4, 39, 40, 41, 42, 46} {
			if !p.eventDone(ev) {
				t.Errorf("一键完成后事件 %d 应做完：end=%s", ev, p.char.EndEvents)
			}
		}
		for _, ev := range []int{69, 70} {
			if !p.eventDone(ev) {
				t.Errorf("宠物转生要的事件 %d 应做完", ev)
			}
		}
		for _, ev := range transNeedEvents {
			if !p.eventDone(ev) {
				t.Errorf("转生要的洞窟事件 %d 应做完", ev)
			}
		}
		for _, ev := range transSixEvents {
			if !p.eventDone(ev) {
				t.Errorf("6 转要的事件 %d 应做完", ev)
			}
		}
		if p.char.NowEvents != "" {
			t.Errorf("一键完成后不应留下进行中旗标：%s", p.char.NowEvents)
		}
		for _, name := range []string{"成人礼", "琉璃洞窟(一)", "深红洞窟", "玄黄洞窟(一)", "碧青的洞窟", "精灵王任务", "萨姆吉尔任务", "泪之石任务", "雷尔任务", "地精灵任务"} {
			st := questStates(w, p, name)
			if !slices.Contains(st, "已完成") || slices.Contains(st, "进行中") {
				t.Errorf("一键完成后「%s」在任务日志里应是已完成：%v", name, st)
			}
		}
		if n := len(p.pets.Pets) ; n > 0 {
			for _, pet := range p.pets.Pets {
				if pet != nil {
					t.Errorf("一键完成不应给宠物")
				}
			}
		}
	})
	// 非 GM 不能用
	w.GmCommand(int(pc.ID), "/mainquest")
	w.GmCommand(int(pc.ID), "/quest 4 done")
	w.Chat(int(pc.ID), "near", "/mainquest", 0, 3)
	w.GmListReq(int(pc.ID), "quest")
	w.Do(func() {
		if e := w.players[int(pc.ID)]; e.char.EndEvents != "" || e.char.NowEvents != "" {
			t.Errorf("非 GM 的 /quest、/mainquest 不应执行：end=%s now=%s", e.char.EndEvents, e.char.NowEvents)
		}
	})
	if _, ok := find[*proto.GmList](pcl.take()); ok {
		t.Error("非 GM 不应拿到任务列表")
	}
}
