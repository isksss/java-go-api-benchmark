package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

// docs/07_テストデータ仕様.md の large データセット。
// マスタと在庫はメモリ上に作る。履歴（入荷予定・出荷指示・受払）は件数が多いので、
// 行番号から決まる乱数（rowRand）で必要なときに作り直す（どの順番で作っても同じ結果になる）。

const seed = 20261210

var d0 = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func day(off int) time.Time { return d0.AddDate(0, 0, off) }

const (
	nWarehouses  = 20
	zonesPerWh   = 10
	nRows        = 25
	nBays        = 40
	nLevels      = 5
	locsPerWh    = zonesPerWh * nRows * nBays * nLevels // 50,000
	nOwners      = 200
	nAdmins      = 10
	nOperators   = 2500
	nViewers     = 490
	maxShipDay   = 13  // 未来の出荷指示・新規の出荷指示の出荷予定日は D0〜D0+13
	minAvailable = 300 // 引当に使う商品の条件（引当可能数の合計）
	noExpiry     = int16(-32768)
)

// 乱数の系列（同じシードから表ごとに別の系列を作る）
const (
	tagMaster = iota + 1
	tagPlan
	tagOrder
	tagTxn
	tagParams
)

func newRand(tag uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, tag)) }

// rowRand は表 tag の i 行目だけで使う乱数。
func rowRand(tag uint64, i int) *rand.Rand { return rand.New(rand.NewPCG(seed+tag<<32, uint64(i))) }

type Item struct {
	owner    int16
	lot, exp bool
	active   bool
	name     string
	category string
	price    int64 // 銭（1/100円）
	weight   int32
	jan      string
}

type Inv struct {
	item   int32
	wh     int8 // 1〜20
	loc    int32
	lot    uint32 // 0 = ロットなし
	expiry int16  // D0 からの日数。noExpiry = 期限なし
	status uint8  // 0 AVAILABLE / 1 HOLD / 2 DAMAGED
	onHand int16
}

var invStatuses = [...]string{"AVAILABLE", "HOLD", "DAMAGED"}

type Data struct {
	scale         float64
	itemsPerOwner int
	items         []Item // item_id - 1
	inv           []Inv  // inventory_id - 1
	// 商品ごと・荷主の倉庫（slot 0/1）ごとの在庫行の範囲
	invStart [][2]int32
	invCount [][2]uint8
	avail    [][2]int32 // 引当可能数（AVAILABLE、出荷予定日 D0+13 でも期限内）
	pickLocs [nWarehouses + 1][]int32
	stockLocs [nWarehouses + 1][]int32 // 有効な PICK と RESERVE
	userWhs  [][]int16                 // user_id - 1
	// 倉庫・荷主ごとの引当に使える商品
	eligible map[[2]int][]int32

	nPlans, nPastOrders, nFutureOrders, nTxns int
}

func ownerWh(owner, slot int) int {
	if slot == 0 {
		return owner%20 + 1
	}
	return (owner+7)%20 + 1
}

func slotOf(owner, wh int) int {
	if ownerWh(owner, 0) == wh {
		return 0
	}
	return 1
}

// ---------------------------------------------------------------
// ロケーション（ID から計算で決まる）
// ---------------------------------------------------------------

type Loc struct {
	id, wh, zone int // zone は zone_id
	code, typ    string
	active       bool
}

func location(id int) Loc {
	idx := id - 1
	wh := idx/locsPerWh + 1
	in := idx % locsPerWh
	z := in / (nRows * nBays * nLevels)
	r := in / (nBays * nLevels) % nRows
	b := in / nLevels % nBays
	l := in % nLevels
	typ := "RESERVE"
	switch {
	case z == 0 && r == nRows-1:
		typ = "INBOUND"
	case z == 1 && r == nRows-1:
		typ = "OUTBOUND"
	case l < 2:
		typ = "PICK"
	}
	return Loc{
		id: id, wh: wh, zone: (wh-1)*zonesPerWh + z + 1,
		code: fmt.Sprintf("%c-%02d-%02d-%02d", 'A'+z, r+1, b+1, l+1),
		typ:  typ, active: id%100 != 0,
	}
}

func zoneType(z int) string {
	switch {
	case z < 6:
		return "AMBIENT"
	case z < 8:
		return "CHILLED"
	}
	return "FROZEN"
}

// ---------------------------------------------------------------
// 商品
// ---------------------------------------------------------------

var categories = []struct{ code, name string }{
	{"FOOD01", "飲料"}, {"FOOD02", "菓子"}, {"FOOD03", "冷凍食品"}, {"FOOD04", "調味料"}, {"FOOD05", "乳製品"},
	{"FOOD06", "米・パン"}, {"FOOD07", "缶詰"}, {"FOOD08", "麺類"}, {"FOOD09", "酒類"}, {"FOOD10", "青果"},
	{"DAILY01", "洗剤"}, {"DAILY02", "文具"}, {"DAILY03", "日用雑貨"}, {"DAILY04", "衛生用品"}, {"DAILY05", "化粧品"},
	{"DAILY06", "台所用品"}, {"DAILY07", "ペット用品"}, {"DAILY08", "園芸用品"}, {"DAILY09", "電池・電球"}, {"DAILY10", "収納用品"},
}

var nameWords = []string{"お徳用", "大容量", "詰替用", "業務用", "限定", "ミニ", "ケース", "セット", "新", "プレミアム",
	"国産", "やわらか", "しっかり", "無添加", "徳用パック", "小分け", "まとめ買い", "ファミリー", "スリム", "定番"}

func itemName(r *rand.Rand, cat string, id int) string {
	name := fmt.Sprintf("%s 商品%d", cat, id)
	target := 10 + r.IntN(31) // 10〜40文字
	for {
		n := []rune(name)
		if len(n) >= target {
			if len(n) > 40 {
				name = string(n[:40])
			}
			return strings.TrimSpace(name)
		}
		name += " " + nameWords[r.IntN(len(nameWords))]
	}
}

func pct(r *rand.Rand, p int) bool { return r.IntN(100) < p }

// ---------------------------------------------------------------
// 組み立て
// ---------------------------------------------------------------

func build(scale float64) *Data {
	d := &Data{scale: scale}
	d.itemsPerOwner = max(10, int(2500*scale))
	d.nPlans = max(100, int(1_000_000*scale))
	d.nPastOrders = max(100, int(3_600_000*scale))
	d.nFutureOrders = max(140, int(1_400_000*scale))
	d.nTxns = max(1000, int(30_000_000*scale))
	r := newRand(tagMaster)

	for id := 1; id <= nWarehouses*locsPerWh; id++ {
		l := location(id)
		if !l.active || (l.typ != "PICK" && l.typ != "RESERVE") {
			continue
		}
		d.stockLocs[l.wh] = append(d.stockLocs[l.wh], int32(id))
		if l.typ == "PICK" {
			d.pickLocs[l.wh] = append(d.pickLocs[l.wh], int32(id))
		}
	}

	nItems := nOwners * d.itemsPerOwner
	d.items = make([]Item, nItems)
	for i := range d.items {
		id := i + 1
		c := categories[r.IntN(len(categories))]
		it := Item{
			owner:    int16(i/d.itemsPerOwner + 1),
			category: c.code,
			price:    1000 + r.Int64N(5_000_000-1000+1),
			weight:   int32(1 + r.IntN(20000)),
			lot:      pct(r, 40),
			exp:      pct(r, 30),
			active:   pct(r, 95),
		}
		it.name = itemName(r, c.name, id)
		if pct(r, 70) {
			it.jan = fmt.Sprintf("49%011d", id)
		}
		d.items[i] = it
	}

	d.invStart = make([][2]int32, nItems)
	d.invCount = make([][2]uint8, nItems)
	d.avail = make([][2]int32, nItems)
	d.inv = make([]Inv, 0, nItems*10)
	for i, it := range d.items {
		for slot := range 2 {
			wh := ownerWh(int(it.owner), slot)
			n := 3 + r.IntN(5) // 3〜7（平均5）
			d.invStart[i][slot] = int32(len(d.inv))
			d.invCount[i][slot] = uint8(n)
			used := map[int32]bool{}
			for k := range n {
				var loc int32
				for {
					if k == 0 {
						loc = d.pickLocs[wh][r.IntN(len(d.pickLocs[wh]))]
					} else {
						loc = d.stockLocs[wh][r.IntN(len(d.stockLocs[wh]))]
					}
					if !used[loc] {
						break
					}
				}
				used[loc] = true
				v := Inv{item: int32(i + 1), wh: int8(wh), loc: loc, expiry: noExpiry}
				if it.lot {
					v.lot = uint32(1 + r.IntN(99_999_999))
				}
				if it.exp {
					if pct(r, 2) {
						v.expiry = int16(-30 + r.IntN(30)) // 期限切れ
					} else {
						v.expiry = int16(r.IntN(731))
					}
				}
				switch x := r.IntN(100); {
				case x < 96:
					v.status = 0
				case x < 99:
					v.status = 1
				default:
					v.status = 2
				}
				if !pct(r, 5) {
					v.onHand = int16(1 + r.IntN(500))
				}
				if v.status == 0 && (v.expiry == noExpiry || int(v.expiry) > maxShipDay) {
					d.avail[i][slot] += int32(v.onHand)
				}
				d.inv = append(d.inv, v)
			}
		}
	}

	d.eligible = map[[2]int][]int32{}
	for i, it := range d.items {
		if !it.active {
			continue
		}
		for slot := range 2 {
			if d.avail[i][slot] >= minAvailable {
				k := [2]int{ownerWh(int(it.owner), slot), int(it.owner)}
				d.eligible[k] = append(d.eligible[k], int32(i+1))
			}
		}
	}

	d.userWhs = make([][]int16, nAdmins+nOperators+nViewers)
	for u := nAdmins; u < len(d.userWhs); u++ {
		n := 1 + r.IntN(3)
		for _, w := range r.Perm(nWarehouses)[:n] {
			d.userWhs[u] = append(d.userWhs[u], int16(w+1))
		}
	}
	return d
}

// users の並び: ADMIN 1〜10、OPERATOR 11〜2510、VIEWER 2511〜3000
func userLogin(id int) (login, name, role string) {
	switch {
	case id <= nAdmins:
		return fmt.Sprintf("admin%04d", id), fmt.Sprintf("管理者%04d", id), "ADMIN"
	case id <= nAdmins+nOperators:
		n := id - nAdmins
		return fmt.Sprintf("op%04d", n), fmt.Sprintf("作業者%04d", n), "OPERATOR"
	}
	n := id - nAdmins - nOperators
	return fmt.Sprintf("vw%04d", n), fmt.Sprintf("閲覧者%04d", n), "VIEWER"
}

func operatorID(r *rand.Rand) int { return nAdmins + 1 + r.IntN(nOperators) }

func lotNo(v uint32) string {
	if v == 0 {
		return ""
	}
	return fmt.Sprintf("L%08d", v)
}

// itemOf は荷主の商品をランダムに選ぶ。
func (d *Data) itemOf(r *rand.Rand, owner int) int {
	return (owner-1)*d.itemsPerOwner + 1 + r.IntN(d.itemsPerOwner)
}

// pickItem はホット商品（item_id % 5 = 0）を 80% で選ぶ（docs/07 のアクセスの偏り）。
func (d *Data) pickItem(r *rand.Rand) int {
	n := len(d.items)
	if pct(r, 80) {
		return 5 * (1 + r.IntN(n/5))
	}
	for {
		id := 1 + r.IntN(n)
		if id%5 != 0 {
			return id
		}
	}
}

// ---------------------------------------------------------------
// 入荷予定（行番号から作る）
// ---------------------------------------------------------------

type PlanLine struct {
	item   int
	lot    string
	expiry *time.Time
	qty    int
}

type Plan struct {
	wh, owner, createdBy int
	planNo, supplier     string
	date                 time.Time
	createdAt, updatedAt time.Time
	lines                []PlanLine
}

var suppliers = []string{"東日本食品株式会社", "西日本物産株式会社", "北海道ミルク", "九州フーズ", "関東日用品", "中部商事", "近畿化学", "東北ファーム", "四国ペーパー", "中国物流資材"}

func (d *Data) plan(i int) Plan {
	r := rowRand(tagPlan, i)
	owner := 1 + r.IntN(nOwners)
	off := -180 + i*180/d.nPlans
	p := Plan{
		owner: owner, wh: ownerWh(owner, r.IntN(2)), createdBy: operatorID(r),
		supplier: suppliers[r.IntN(len(suppliers))], date: day(off),
	}
	p.planNo = fmt.Sprintf("IP-%s-%07d", p.date.Format("20060102"), i+1)
	p.createdAt = p.date.AddDate(0, 0, -3).Add(time.Duration(r.IntN(86400)) * time.Second)
	p.updatedAt = p.date.Add(time.Duration(8*3600+r.IntN(36000)) * time.Second)
	n := 1 + r.IntN(9) // 1〜9（平均5）
	used := map[int]bool{}
	for len(p.lines) < n {
		item := d.itemOf(r, owner)
		if used[item] {
			continue
		}
		used[item] = true
		it := d.items[item-1]
		l := PlanLine{item: item, qty: 1 + r.IntN(500)}
		if it.lot {
			l.lot = fmt.Sprintf("L%08d", 1+r.IntN(99_999_999))
		}
		if it.exp {
			t := day(off + 30 + r.IntN(700))
			l.expiry = &t
		}
		p.lines = append(p.lines, l)
	}
	return p
}

// ---------------------------------------------------------------
// 出荷指示（行番号から作る）
// ---------------------------------------------------------------

type OrderLine struct{ item, qty int }

type ShipTo struct{ name, postal, pref, address, phone string }

type Order struct {
	wh, owner, priority, createdBy, version int
	orderNo, status                         string
	date                                    time.Time
	shipTo                                  ShipTo
	createdAt, updatedAt                    time.Time
	allocatedAt, shippedAt, cancelledAt     *time.Time
	lines                                   []OrderLine
}

var (
	familyNames = []string{"山田", "鈴木", "佐藤", "田中", "高橋", "伊藤", "渡辺", "中村", "小林", "加藤"}
	givenNames  = []string{"太郎", "花子", "一郎", "次郎", "三郎", "陽子", "美咲", "大輔", "健太", "由美"}
	prefectures = []string{"東京都", "大阪府", "神奈川県", "愛知県", "北海道", "福岡県", "埼玉県", "千葉県", "兵庫県", "京都府"}
	lineWeights = []int{20, 20, 20, 15, 15, 10} // 1〜6明細（平均 約3）
)

func randShipTo(r *rand.Rand) ShipTo {
	return ShipTo{
		name:    familyNames[r.IntN(len(familyNames))] + " " + givenNames[r.IntN(len(givenNames))],
		postal:  fmt.Sprintf("%07d", r.IntN(10_000_000)),
		pref:    prefectures[r.IntN(len(prefectures))],
		address: fmt.Sprintf("中央区本町%d-%d-%d", 1+r.IntN(9), 1+r.IntN(30), 1+r.IntN(20)),
		phone:   fmt.Sprintf("0%d-%04d-%04d", 3+r.IntN(6), r.IntN(10000), r.IntN(10000)),
	}
}

func weighted(r *rand.Rand, w []int) int {
	x := r.IntN(100)
	for i, v := range w {
		if x < v {
			return i
		}
		x -= v
	}
	return len(w) - 1
}

func (d *Data) nOrders() int { return d.nPastOrders + d.nFutureOrders }

func (d *Data) order(i int) Order {
	r := rowRand(tagOrder, i)
	owner := 1 + r.IntN(nOwners)
	slot := r.IntN(2)
	o := Order{owner: owner, wh: ownerWh(owner, slot), createdBy: operatorID(r), shipTo: randShipTo(r), priority: 5}
	future := i >= d.nPastOrders
	if future {
		o.date = day((i - d.nPastOrders) * (maxShipDay + 1) / d.nFutureOrders)
	} else {
		o.date = day(-180 + i*180/d.nPastOrders)
	}
	if !pct(r, 60) {
		o.priority = 1 + r.IntN(9)
	}
	o.orderNo = fmt.Sprintf("SO-%s-%07d", o.date.Format("20060102"), i+1)
	o.createdAt = o.date.AddDate(0, 0, -2).Add(time.Duration(r.IntN(86400)) * time.Second)
	o.updatedAt = o.createdAt
	switch {
	case future:
		o.status = "RECEIVED"
	case pct(r, 97):
		o.status, o.version = "SHIPPED", 2
		a := o.date.AddDate(0, 0, -1).Add(time.Duration(r.IntN(86400)) * time.Second)
		s := o.date.Add(time.Duration(9*3600+r.IntN(28800)) * time.Second)
		o.allocatedAt, o.shippedAt, o.updatedAt = &a, &s, s
	default:
		o.status, o.version = "CANCELLED", 1
		c := o.date.AddDate(0, 0, -1).Add(time.Duration(r.IntN(86400)) * time.Second)
		o.cancelledAt, o.updatedAt = &c, c
	}
	n := 1 + weighted(r, lineWeights)
	pool := d.eligible[[2]int{o.wh, owner}]
	used := map[int]bool{}
	for tries := 0; len(o.lines) < n && tries < 100; tries++ {
		var item, qty int
		if future && len(pool) > 0 {
			// 未来の出荷指示は S1 の A18 で引当てるので、引当可能な商品・少量にする
			item, qty = int(pool[r.IntN(len(pool))]), 1+r.IntN(3)
		} else {
			item, qty = d.itemOf(r, owner), 1+r.IntN(20)
		}
		if used[item] {
			continue
		}
		used[item] = true
		o.lines = append(o.lines, OrderLine{item: item, qty: qty})
	}
	return o
}

// ---------------------------------------------------------------
// 受払履歴（行番号から作る）
// ---------------------------------------------------------------

type Txn struct {
	inv        int // inventory_id
	typ        string
	qty        int
	refType    string
	refID      int64
	user       int
	occurredAt time.Time
}

func (d *Data) txn(i int) Txn {
	r := rowRand(tagTxn, i)
	item := d.pickItem(r)
	slot := r.IntN(2)
	inv := int(d.invStart[item-1][slot]) + r.IntN(int(d.invCount[item-1][slot])) + 1
	off := -365 + i*365/d.nTxns
	t := Txn{inv: inv, user: operatorID(r), occurredAt: day(off).Add(time.Duration(r.Int64N(86_400_000_000)) * time.Microsecond)}
	q := 1 + r.IntN(50)
	switch x := r.IntN(100); {
	case x < 30:
		t.typ, t.qty, t.refType, t.refID = "RECEIVE", q, "INBOUND_PLAN", int64(1+r.IntN(d.nPlans))
	case x < 80:
		t.typ, t.qty, t.refType, t.refID = "SHIP", -q, "OUTBOUND_ORDER", int64(1+r.IntN(d.nPastOrders))
	case x < 88:
		t.typ, t.qty, t.refType = "MOVE_OUT", -q, "INVENTORY_MOVE"
	case x < 96:
		t.typ, t.qty, t.refType = "MOVE_IN", q, "INVENTORY_MOVE"
	default:
		t.typ, t.qty, t.refType = "ADJUST", q-25, "ADJUST"
		if t.qty == 0 {
			t.qty = 1
		}
		t.user = 1 + r.IntN(nAdmins)
	}
	return t
}
