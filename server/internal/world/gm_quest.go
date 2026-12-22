package world

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"sa/server/internal/proto"
)

// GM 的任务列表（/quest）与一键完成常用主线（/mainquest）。
//
// 任务名与事件编号的对应以任务日志资料 jobdaily.txt 为准（每一行写了任务名，以及它进行中 / 已完成时成立的 NOWEV / ENDEV 条件），
// 各阶段旗标再对照任务交换 NPC 参数里的 EventNo / EndSetFlg / CleanFlg。
// 列表只收 jobdaily.txt 里有名字、而且这台服务端的 NPC 资料里有办法设起旗标的任务；
// jobdaily.txt 里有名字但这台服务端没有任何 NPC 会设这些旗标的（133 海贼王的遗迹、137..144、170、185..188、190..199、204..217 等）不列。
//
// 设成"完成"时照正常做完任务后的旗标状态：
//   - 把做完时会设上的"做完"旗标都设上（多阶段任务包含前面各阶段的）；
//   - 清掉这个任务各阶段的"进行中"旗标——正常交付时该阶段的 EventNo 就是这个旗标，exEndFlags 会清掉它；
//     EventNo 为 -1 的阶段原版本来就不清（例如天空之岛 69..72），这里也不清，免得和正常流程的状态不一样。
// 只改旗标：不发任务奖励的道具、宠物、石币，也不加第一次做完任务的冒险声望。

type gmQuest struct {
	ID    int    // 列表里的编号：任务做完时的事件编号（jobdaily.txt "已完成"那一行的 ENDEV）
	Name  string // jobdaily.txt 里的任务名
	Done  []int  // 正常做完后设上的"做完"旗标
	Start []int  // 接到任务时设上的"进行中"旗标
	Flags []int  // 这个任务用到的全部事件编号（清掉进行中 / 清除时用）
	Keep  []int  // 做完时要保留（必要时补上）的"进行中"旗标
	Note  string // 列表里的补充说明
}

var gmQuests = []gmQuest{
	{ID: 1, Name: "塔姆塔姆村药草", Done: []int{1}, Start: []int{1}, Flags: []int{1}},
	{ID: 2, Name: "弥生与日美子的友谊", Done: []int{2}, Start: []int{2}, Flags: []int{2}},
	{ID: 3, Name: "亚姆亚姆的斧头(一)", Done: []int{3}, Start: []int{3}, Flags: []int{3}},
	{ID: 4, Name: "成人礼", Done: []int{4}, Start: []int{4}, Flags: []int{4}, Note: "洞窟任务、宠物转生等的前提"},
	{ID: 5, Name: "亚姆亚姆的斧头(二)", Done: []int{5}, Start: []int{5}, Flags: []int{5}},
	{ID: 6, Name: "哥亚山小猪传情任务(一)", Done: []int{6}, Start: []int{6}, Flags: []int{6}},
	{ID: 8, Name: "哥亚山小猪传情任务(二)", Done: []int{7, 8}, Start: []int{7}, Flags: []int{7, 8}},
	{ID: 11, Name: "梦德洞窟", Done: []int{9, 10, 11, 12}, Start: []int{9}, Flags: []int{9, 10, 11, 12}},
	{ID: 13, Name: "老人萨顿的请求", Done: []int{13}, Start: []int{13}, Flags: []int{13}},
	{ID: 15, Name: "恐龙博士(一)", Done: []int{15}, Start: []int{15}, Flags: []int{15}},
	{ID: 16, Name: "恐龙博士(二)", Done: []int{16}, Start: []int{16}, Flags: []int{16}},
	{ID: 17, Name: "龙穴之谜", Done: []int{17}, Start: []int{17}, Flags: []int{17}},
	{ID: 18, Name: "伐木任务", Done: []int{18, 19}, Start: []int{18}, Flags: []int{18, 19}},
	{ID: 22, Name: "强恩一族", Done: []int{20, 21, 22}, Start: []int{20}, Flags: []int{20, 21, 22}},
	{ID: 25, Name: "小猪爱情故事", Done: []int{23, 25}, Start: []int{23}, Flags: []int{23, 24, 25, 26}, Note: "两条分支，按 23+25 这条设"},
	{ID: 27, Name: "打矿", Done: []int{27}, Start: []int{27}, Flags: []int{27}},
	{ID: 31, Name: "五兄弟之谜", Done: []int{28, 31}, Start: []int{28}, Flags: []int{28, 31}},
	{ID: 54, Name: "黄金羚羊之谜", Done: []int{29, 30, 54}, Start: []int{30}, Flags: []int{29, 30, 54}},
	{ID: 34, Name: "梦幻洞窟", Done: []int{32, 33, 34}, Start: []int{32}, Flags: []int{32, 33, 34}},
	{ID: 35, Name: "卡坦的愿望", Done: []int{35}, Start: []int{35}, Flags: []int{35}},
	{ID: 38, Name: "信差马祖", Done: []int{37, 38}, Start: []int{37}, Flags: []int{37, 38}},
	{ID: 39, Name: "琉璃洞窟(一)", Done: []int{39}, Start: []int{39}, Flags: []int{39}, Note: "转生要的四个洞窟之一"},
	{ID: 40, Name: "深红洞窟", Done: []int{40}, Start: []int{40}, Flags: []int{40}, Note: "转生要的四个洞窟之一"},
	{ID: 42, Name: "玄黄洞窟(一)", Done: []int{41, 42}, Start: []int{41}, Flags: []int{41, 42}, Note: "转生要的四个洞窟之一"},
	{ID: 47, Name: "猜谜三兄弟", Done: []int{44, 47}, Start: []int{44}, Flags: []int{44, 47}},
	{ID: 45, Name: "四宝玉之谜", Done: []int{45}, Start: []int{45}, Flags: []int{45}},
	{ID: 46, Name: "碧青的洞窟", Done: []int{46}, Start: []int{46}, Flags: []int{46}, Note: "转生要的四个洞窟之一"},
	{ID: 53, Name: "漆黑洞窟", Done: []int{53}, Flags: []int{53}, Note: "考古家的任务"},
	{ID: 63, Name: "萨姆吉尔任务", Done: []int{63}, Start: []int{63}, Flags: []int{63}, Note: "6 转的条件之一"},
	{ID: 64, Name: "四圣石任务", Done: []int{55, 56, 57, 64, 65, 66, 67, 68}, Start: []int{64}, Flags: []int{55, 56, 57, 64, 65, 66, 67, 68}},
	{ID: 72, Name: "精灵王任务", Done: []int{69, 70, 71, 72}, Start: []int{69}, Flags: []int{69, 70, 71, 72}, Note: "天空之岛；69、70 是宠物转生的条件"},
	{ID: 81, Name: "金飞任务", Done: []int{81}, Start: []int{81}, Flags: []int{81}},
	{ID: 82, Name: "动物园任务", Done: []int{82, 83}, Start: []int{82}, Flags: []int{82, 83}},
	{ID: 84, Name: "神秘老人任务", Done: []int{84}, Start: []int{84}, Flags: []int{84}},
	{ID: 85, Name: "流浪铸造师", Done: []int{85}, Flags: []int{85}},
	{ID: 87, Name: "盐矿任务", Done: []int{86, 87}, Start: []int{86}, Flags: []int{86, 87}},
	{ID: 89, Name: "水怪任务", Done: []int{88, 89}, Start: []int{88}, Flags: []int{88, 89}},
	{ID: 97, Name: "水城爱情故事A", Done: []int{92, 94, 95, 96, 97}, Start: []int{92}, Flags: []int{92, 94, 95, 96, 97}},
	{ID: 107, Name: "水城爱情故事B", Done: []int{90, 91, 92, 93, 107}, Start: []int{92}, Flags: []int{90, 91, 92, 93, 107}},
	{ID: 105, Name: "小小战士大大志向", Done: []int{98, 101, 102, 103, 104, 105}, Start: []int{98}, Flags: []int{98, 99, 100, 101, 102, 103, 104, 105}},
	{ID: 110, Name: "火神祭任务", Done: []int{110}, Start: []int{110}, Flags: []int{110}},
	{ID: 111, Name: "火灵勇士任务", Done: []int{111}, Start: []int{111}, Flags: []int{111}, Note: "雷尔任务的前置"},
	{ID: 112, Name: "火城黑虎任务", Done: []int{112}, Start: []int{112}, Flags: []int{112}},
	{ID: 121, Name: "风城小猪任务", Done: []int{113, 121}, Start: []int{113}, Flags: []int{113, 121}},
	{ID: 114, Name: "风城王子任务", Done: []int{114}, Start: []int{114}, Flags: []int{114}},
	{ID: 115, Name: "贪婪的林务局长", Done: []int{115}, Start: []int{115}, Flags: []int{115}, Note: "雷尔任务的前置"},
	{ID: 116, Name: "水城顽皮公主", Done: []int{116, 124}, Start: []int{124}, Flags: []int{116, 124}, Note: "雷尔任务的前置"},
	{ID: 125, Name: "拯救布洛多多", Done: []int{125}, Start: []int{125}, Flags: []int{125}},
	{ID: 126, Name: "海贼王的秘宝", Done: []int{126}, Start: []int{126}, Flags: []int{126}},
	{ID: 136, Name: "泪之石任务", Done: []int{136}, Start: []int{136}, Flags: []int{136}, Note: "6 转的条件之一"},
	{ID: 145, Name: "恶霸任务", Done: []int{145}, Start: []int{145}, Flags: []int{145}, Note: "转职任务"},
	{ID: 172, Name: "地精灵任务", Done: []int{171, 172, 173, 174}, Start: []int{171}, Flags: []int{171, 172, 173, 174}, Note: "雷尔任务的前置"},
	{ID: 176, Name: "雷尔任务", Done: []int{175, 176}, Start: []int{175}, Flags: []int{175, 176}, Note: "6 转的条件之一"},
	{ID: 180, Name: "玛蕾菲雅全新宠物力量之谜", Done: []int{177, 180}, Start: []int{177}, Flags: []int{177, 178, 180}},
}

// gmMainQuests 是"一键完成常用主线"设成完成的任务（gmQuests 的编号）：
// 成人礼（4，洞窟任务与宠物转生的前提）、转生要的四个洞窟（琉璃 39、深红 40、玄黄 42、碧青 46）、
// 精灵王任务（72，其中 69、70 连同成人礼是宠物转生的条件）、6 转的条件（萨姆吉尔任务 63、泪之石任务 136、雷尔任务 176）
// 与雷尔任务的前置（地精灵任务 172、水城顽皮公主 116、火灵勇士任务 111、贪婪的林务局长 115）。
var gmMainQuests = []int{4, 39, 40, 42, 46, 72, 63, 136, 172, 116, 111, 115, 176}

func gmQuestByID(id int) *gmQuest {
	for i := range gmQuests {
		if gmQuests[i].ID == id {
			return &gmQuests[i]
		}
	}
	return nil
}

func joinInts(list []int) string {
	parts := make([]string, len(list))
	for i, n := range list {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

// gmQuestInfo 是列表里编号与名字后面的说明：完成旗标、任务用到的事件编号、补充。
func (q *gmQuest) info() string {
	var parts []string
	if len(q.Done) > 1 || q.Done[0] != q.ID {
		parts = append(parts, "完成旗标 "+joinInts(q.Done))
	}
	if len(q.Flags) > 1 {
		parts = append(parts, "事件 "+joinInts(q.Flags))
	}
	if q.Note != "" {
		parts = append(parts, q.Note)
	}
	return strings.Join(parts, "　")
}

// set 把任务设成 done（完成）/ now（进行中）/ clear（清除）。
func (q *gmQuest) set(p *entity, mode string) {
	switch mode {
	case "done":
		for _, ev := range q.Done {
			p.setEventDone(ev)
		}
		for _, ev := range q.Flags {
			if !slices.Contains(q.Keep, ev) && p.eventNow(ev) {
				p.clearEventNow(ev)
			}
		}
		for _, ev := range q.Keep {
			p.setEventNow(ev)
		}
	case "now":
		for _, ev := range q.Done {
			setFlag(&p.char.EndEvents, ev, false)
		}
		for _, ev := range q.Start {
			p.setEventNow(ev)
		}
		p.questDirty = true
	case "clear":
		for _, ev := range q.Flags {
			p.clearEvent(ev)
		}
	}
}

// gmQuestList 是 GM 窗口"任务列表"的"选择"清单（GmListReq "quest"）。
func gmQuestList() []proto.GmEntry {
	out := make([]proto.GmEntry, 0, len(gmQuests))
	for i := range gmQuests {
		q := &gmQuests[i]
		out = append(out, proto.GmEntry{ID: q.ID, Name: q.Name, Info: q.info()})
	}
	return out
}

// gmQuestCommand 是 /quest 编号 [done|now|clear]：按任务列表的编号设任务。编号也可以是任务用到的阶段事件编号（只对得上一个任务时）。
func (w *World) gmQuestCommand(e *entity, f []string) string {
	if len(f) < 2 {
		return "用法：/quest 编号 [done|now|clear]（编号是任务列表里的编号）"
	}
	n, err := strconv.Atoi(f[1])
	if err != nil {
		return "用法：/quest 编号 [done|now|clear]（编号是任务列表里的编号）"
	}
	mode := "done"
	if len(f) > 2 {
		mode = f[2]
	}
	if mode != "done" && mode != "now" && mode != "clear" {
		return "用法：/quest 编号 [done|now|clear]"
	}
	q := gmQuestByID(n)
	if q == nil { // 阶段事件编号：只对得上一个任务才算
		var hit []*gmQuest
		for i := range gmQuests {
			if slices.Contains(gmQuests[i].Flags, n) {
				hit = append(hit, &gmQuests[i])
			}
		}
		if len(hit) == 1 {
			q = hit[0]
		}
	}
	if q == nil {
		return fmt.Sprintf("任务列表里没有编号 %d（在 GM 窗口「任务列表」点「选择」可以按名字挑；单个旗标用 /event）", n)
	}
	if mode == "now" && len(q.Start) == 0 {
		return fmt.Sprintf("「%s」没有进行中的阶段，只能设成 done 或 clear", q.Name)
	}
	q.set(e, mode)
	w.saveProgress(e)
	w.flushQuests(e)
	label := map[string]string{"done": "完成", "now": "进行中", "clear": "清除"}[mode]
	return fmt.Sprintf("任务「%s」（%d）设为%s。做完：%s　进行中：%s", q.Name, q.ID, label, e.char.EndEvents, e.char.NowEvents)
}

// gmMainQuestCommand 是 /mainquest：一键把常用主线任务设成完成。
func (w *World) gmMainQuestCommand(e *entity) string {
	var names []string
	for _, id := range gmMainQuests {
		q := gmQuestByID(id)
		if q == nil {
			continue
		}
		q.set(e, "done")
		names = append(names, q.Name)
	}
	w.saveProgress(e)
	w.flushQuests(e)
	return fmt.Sprintf("已完成常用主线：%s（只改任务旗标，不发奖励）。做完：%s　进行中：%s", strings.Join(names, "、"), e.char.EndEvents, e.char.NowEvents)
}
