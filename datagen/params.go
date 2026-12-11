package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// 負荷試験のパラメーターファイル（docs/07「負荷試験のパラメーターファイル」）。
// どの行にも、その行の倉庫を担当するユーザーの loginId を入れる（403 が出ないように）。
// k6 は各ファイルを先頭から順番に使う。

const (
	nParamRows   = 200_000
	nLoadOps     = 1000 // users.csv に入れる OPERATOR（op0001〜op1000）
	nLoadViewers = 200  // users.csv に入れる VIEWER（vw0001〜vw0200）
	nBulkBatches = 500  // A15 の一括登録（100件ずつ）
)

type params struct {
	d       *Data
	r       *rand.Rand
	dir     string
	ops     [nWarehouses + 1][]string // 倉庫を担当する負荷試験用 OPERATOR
	viewers [nWarehouses + 1][]string
	owners  [nWarehouses + 1][]int // 倉庫を使う荷主
}

func writeParams(d *Data, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	p := &params{d: d, r: newRand(tagParams), dir: dir}
	for u := nAdmins + 1; u <= nAdmins+nLoadOps; u++ {
		login, _, _ := userLogin(u)
		for _, w := range d.userWhs[u-1] {
			p.ops[w] = append(p.ops[w], login)
		}
	}
	for u := nAdmins + nOperators + 1; u <= nAdmins+nOperators+nLoadViewers; u++ {
		login, _, _ := userLogin(u)
		for _, w := range d.userWhs[u-1] {
			p.viewers[w] = append(p.viewers[w], login)
		}
	}
	for o := 1; o <= nOwners; o++ {
		p.owners[ownerWh(o, 0)] = append(p.owners[ownerWh(o, 0)], o)
		p.owners[ownerWh(o, 1)] = append(p.owners[ownerWh(o, 1)], o)
	}
	for _, f := range []func() error{p.users, p.itemReads, p.itemSearches, p.inventorySearches, p.summaries,
		p.orderSearches, p.orderReads, p.newOrders, p.bulkOrders, p.newInbounds, p.moves, p.itemUpdates,
		p.allocateOrders, p.lockOrders} {
		if err := f(); err != nil {
			return err
		}
	}
	return nil
}

func (p *params) write(name, header string, n int, row func(i int) string) error {
	f, err := os.Create(filepath.Join(p.dir, name))
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	fmt.Fprintln(w, header)
	for i := range n {
		if s := row(i); s != "" {
			fmt.Fprintln(w, s)
		}
	}
	return w.Flush()
}

func (p *params) op(wh int) string { return p.ops[wh][p.r.IntN(len(p.ops[wh]))] }

func (p *params) viewer(wh int) string {
	if len(p.viewers[wh]) == 0 {
		return p.op(wh)
	}
	return p.viewers[wh][p.r.IntN(len(p.viewers[wh]))]
}

// reader は参照系のユーザー（VIEWER と OPERATOR を半々）。
func (p *params) reader(wh int) string {
	if pct(p.r, 50) {
		return p.viewer(wh)
	}
	return p.op(wh)
}

func date(off int) string { return day(off).Format("2006-01-02") }

func (p *params) users() error {
	var rows []string
	for u := 1; u <= nAdmins; u++ {
		l, _, role := userLogin(u)
		rows = append(rows, l+","+role)
	}
	for u := nAdmins + 1; u <= nAdmins+nLoadOps; u++ {
		l, _, role := userLogin(u)
		rows = append(rows, l+","+role)
	}
	for u := nAdmins + nOperators + 1; u <= nAdmins+nOperators+nLoadViewers; u++ {
		l, _, role := userLogin(u)
		rows = append(rows, l+","+role)
	}
	return p.write("users.csv", "loginId,role", len(rows), func(i int) string { return rows[i] })
}

// A04・A10
func (p *params) itemReads() error {
	return p.write("item_reads.csv", "loginId,itemId,warehouseId,from,to", nParamRows, func(int) string {
		item := p.d.pickItem(p.r)
		wh := ownerWh(int(p.d.items[item-1].owner), p.r.IntN(2))
		from := -365 + p.r.IntN(335)
		return fmt.Sprintf("%s,%d,%d,%s,%s", p.reader(wh), item, wh, date(from), date(from+p.r.IntN(31)))
	})
}

// A05
func (p *params) itemSearches() error {
	return p.write("item_searches.csv", "loginId,ownerId,keyword", nParamRows, func(int) string {
		item := p.d.pickItem(p.r)
		owner := int(p.d.items[item-1].owner)
		var kw string
		switch x := p.r.IntN(100); {
		case x < 35:
			kw = fmt.Sprintf("SKU-%07d", item)[:10] // 前方一致（約10件）
		case x < 50:
			kw = fmt.Sprintf("SKU-%07d", item)[:9] // 前方一致（約100件）
		case x < 75:
			kw = nameWords[p.r.IntN(len(nameWords))] // 部分一致（多い）
		default:
			kw = fmt.Sprintf("商品%d", item) // 部分一致（少ない）
		}
		return fmt.Sprintf("%s,%d,%s", p.reader(ownerWh(owner, 0)), owner, kw)
	})
}

// A08（itemId 60%、locationCode 前方一致 30%、ownerId + status 10%）
func (p *params) inventorySearches() error {
	return p.write("inventory_searches.csv", "loginId,warehouseId,itemId,locationCode,ownerId,status", nParamRows, func(int) string {
		switch x := p.r.IntN(100); {
		case x < 60:
			item := p.d.pickItem(p.r)
			wh := ownerWh(int(p.d.items[item-1].owner), p.r.IntN(2))
			return fmt.Sprintf("%s,%d,%d,,,", p.reader(wh), wh, item)
		case x < 90:
			wh := 1 + p.r.IntN(nWarehouses)
			loc := location(int(p.d.stockLocs[wh][p.r.IntN(len(p.d.stockLocs[wh]))]))
			return fmt.Sprintf("%s,%d,,%s,,", p.reader(wh), wh, loc.code[:7]) // ゾーン-列-連（5ロケーション）
		default:
			wh := 1 + p.r.IntN(nWarehouses)
			st := "AVAILABLE"
			if pct(p.r, 30) {
				st = "HOLD"
			}
			return fmt.Sprintf("%s,%d,,,%d,%s", p.reader(wh), wh, p.owners[wh][p.r.IntN(len(p.owners[wh]))], st)
		}
	})
}

// A09
func (p *params) summaries() error {
	pages := max(1, (p.d.itemsPerOwner+49)/50)
	return p.write("summaries.csv", "loginId,warehouseId,ownerId,page", nParamRows, func(int) string {
		wh := 1 + p.r.IntN(nWarehouses)
		page := 1
		if !pct(p.r, 70) {
			page = 1 + p.r.IntN(pages)
		}
		return fmt.Sprintf("%s,%d,%d,%d", p.reader(wh), wh, p.owners[wh][p.r.IntN(len(p.owners[wh]))], page)
	})
}

// A17（期間は D0〜D0+13 の中の7日以内）
func (p *params) orderSearches() error {
	return p.write("order_searches.csv", "loginId,warehouseId,shipDateFrom,shipDateTo,ownerId,status", nParamRows, func(int) string {
		wh := 1 + p.r.IntN(nWarehouses)
		from := p.r.IntN(maxShipDay + 1)
		to := min(maxShipDay, from+p.r.IntN(7))
		owner, status := "", ""
		if pct(p.r, 20) {
			owner = fmt.Sprint(p.owners[wh][p.r.IntN(len(p.owners[wh]))])
		}
		if pct(p.r, 20) {
			status = []string{"RECEIVED", "ALLOCATED", "SHIPPED"}[p.r.IntN(3)]
		}
		return fmt.Sprintf("%s,%d,%s,%s,%s,%s", p.reader(wh), wh, date(from), date(to), owner, status)
	})
}

// A16
func (p *params) orderReads() error {
	return p.write("order_reads.csv", "loginId,outboundOrderId", nParamRows, func(int) string {
		i := p.r.IntN(p.d.nOrders())
		return fmt.Sprintf("%s,%d", p.reader(p.d.order(i).wh), i+1)
	})
}

// orderLines は倉庫・荷主の引当可能な商品から明細を作る（"itemId:qty|..."）。
func (p *params) orderLines(pool []int32, maxLines int) string {
	var hot []int32
	for _, it := range pool {
		if it%5 == 0 {
			hot = append(hot, it)
		}
	}
	n := min(len(pool), 1+p.r.IntN(maxLines))
	used := map[int32]bool{}
	var parts []string
	for tries := 0; len(parts) < n && tries < 50; tries++ {
		src := pool
		if len(hot) > 0 && pct(p.r, 80) {
			src = hot
		}
		it := src[p.r.IntN(len(src))]
		if used[it] {
			continue
		}
		used[it] = true
		parts = append(parts, fmt.Sprintf("%d:%d", it, 1+p.r.IntN(3)))
	}
	return strings.Join(parts, "|")
}

// newOrder は1件の出荷指示（倉庫を担当する OPERATOR と一緒）。
func (p *params) newOrder(wh int, login string) string {
	for {
		owner := p.owners[wh][p.r.IntN(len(p.owners[wh]))]
		pool := p.d.eligible[[2]int{wh, owner}]
		if len(pool) == 0 {
			continue
		}
		prio := 5
		if !pct(p.r, 60) {
			prio = 1 + p.r.IntN(9)
		}
		return fmt.Sprintf("%s,%d,%d,%s,%d,%s", login, wh, owner, date(1+p.r.IntN(maxShipDay)), prio, p.orderLines(pool, 5))
	}
}

const orderHeader = "loginId,warehouseId,ownerId,requestedShipDate,priority,lines"

// A14（明細1〜5、数量1〜3。引当可能な在庫がある商品だけ）
func (p *params) newOrders() error {
	return p.write("new_orders.csv", orderHeader, nParamRows, func(int) string {
		wh := 1 + p.r.IntN(nWarehouses)
		return p.newOrder(wh, p.op(wh))
	})
}

// A15（100件ずつ。同じバッチは同じユーザー・同じ倉庫）
func (p *params) bulkOrders() error {
	var login string
	var wh int
	return p.write("bulk_orders.csv", orderHeader, nBulkBatches*100, func(i int) string {
		if i%100 == 0 {
			wh = 1 + p.r.IntN(nWarehouses)
			login = p.op(wh)
		}
		return p.newOrder(wh, login)
	})
}

// A11・A12（lines は "itemId:qty:lotNo:expiryDate:locationCode|..."）
func (p *params) newInbounds() error {
	return p.write("new_inbounds.csv", "loginId,warehouseId,ownerId,plannedDate,supplierName,lines", nParamRows, func(int) string {
		wh := 1 + p.r.IntN(nWarehouses)
		owner := p.owners[wh][p.r.IntN(len(p.owners[wh]))]
		n := 1 + p.r.IntN(5)
		used := map[int]bool{}
		var parts []string
		for len(parts) < n {
			item := p.d.itemOf(p.r, owner)
			it := p.d.items[item-1]
			if used[item] || !it.active {
				continue
			}
			used[item] = true
			lot, exp := "", ""
			if it.lot {
				lot = fmt.Sprintf("L%08d", 1+p.r.IntN(99_999_999))
			}
			if it.exp {
				exp = date(30 + p.r.IntN(700))
			}
			loc := location(int(p.d.stockLocs[wh][p.r.IntN(len(p.d.stockLocs[wh]))]))
			parts = append(parts, fmt.Sprintf("%d:%d:%s:%s:%s", item, 1+p.r.IntN(100), lot, exp, loc.code))
		}
		return fmt.Sprintf("%s,%d,%d,%s,%s,%s", p.op(wh), wh, owner, date(1+p.r.IntN(7)),
			suppliers[p.r.IntN(len(suppliers))], strings.Join(parts, "|"))
	})
}

// A13（移動元は AVAILABLE で在庫が多い行、数量1）
func (p *params) moves() error {
	return p.write("moves.csv", "loginId,inventoryId,toLocationCode,qty", nParamRows, func(int) string {
		for {
			item := p.d.pickItem(p.r)
			slot := p.r.IntN(2)
			start, n := int(p.d.invStart[item-1][slot]), int(p.d.invCount[item-1][slot])
			k := start + p.r.IntN(n)
			v := p.d.inv[k]
			if v.status != 0 || v.onHand < 200 {
				continue
			}
			wh := int(v.wh)
			to := p.d.stockLocs[wh][p.r.IntN(len(p.d.stockLocs[wh]))]
			if to == v.loc {
				continue
			}
			return fmt.Sprintf("%s,%d,%s,1", p.op(wh), k+1, location(int(to)).code)
		}
	})
}

// A07（更新は ADMIN だけ）。商品は重複させない。k6 は DB を作り直すまで各行を1回だけ使うので、
// version はいつも 0 で、同じ商品を同時に更新することもない（docs/07 の「範囲を分ける」の代わり）。
func (p *params) itemUpdates() error {
	used := map[int]bool{}
	n := min(100_000, len(p.d.items)/2)
	return p.write("item_updates.csv", "itemId,itemName,janCode,categoryCode,unitPrice,weightG", n, func(int) string {
		for {
			id := 1 + p.r.IntN(len(p.d.items))
			it := p.d.items[id-1]
			if used[id] || !it.active || strings.Contains(it.name, ",") {
				continue
			}
			used[id] = true
			return fmt.Sprintf("%d,%s,%s,%s,%d.%02d,%d", id, it.name, it.jan, it.category, it.price/100, it.price%100, it.weight)
		}
	})
}

// S1 の A18（未来の RECEIVED の出荷指示。1件ずつ1回だけ使う）
func (p *params) allocateOrders() error {
	return p.write("allocate_orders.csv", "loginId,outboundOrderId", p.d.nFutureOrders, func(i int) string {
		o := p.d.order(p.d.nPastOrders + i)
		if len(o.lines) == 0 {
			return ""
		}
		return fmt.Sprintf("%s,%d", p.op(o.wh), p.d.nPastOrders+i+1)
	})
}

// S7（ホット商品のうち固定の10商品だけを明細に持つ出荷指示）
func (p *params) lockOrders() error {
	var bestKey [2]int
	var best []int32
	keys := make([][2]int, 0, len(p.d.eligible))
	for k := range p.d.eligible {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b [2]int) int { return a[0]*1000 + a[1] - (b[0]*1000 + b[1]) })
	for _, k := range keys {
		var hot []int32
		for _, it := range p.d.eligible[k] {
			if it%5 == 0 {
				hot = append(hot, it)
			}
		}
		if len(hot) > len(best) {
			best, bestKey = hot, k
		}
	}
	slot := slotOf(bestKey[1], bestKey[0])
	slices.SortFunc(best, func(a, b int32) int { return int(p.d.avail[b-1][slot] - p.d.avail[a-1][slot]) })
	ten := best[:min(10, len(best))]
	wh, owner := bestKey[0], bestKey[1]
	return p.write("lock_orders.csv", orderHeader, nParamRows, func(int) string {
		return fmt.Sprintf("%s,%d,%d,%s,5,%s", p.op(wh), wh, owner, date(1+p.r.IntN(maxShipDay)), p.orderLines(ten, 3))
	})
}
