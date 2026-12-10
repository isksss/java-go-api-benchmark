package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func connect(ctx context.Context, db string) (*pgx.Conn, error) {
	c, err := pgx.Connect(ctx, fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s",
		env("DB_HOST", "localhost"), env("DB_PORT", "55432"), db, env("DB_USER", "swms"), env("DB_PASSWORD", "swms")))
	if err != nil {
		return nil, err
	}
	// 接続ユーザーの statement_timeout（10秒）などは投入には短すぎるので外す。
	// 外部キーのトリガーは止める（投入するデータは生成側で整合させている）。
	_, err = c.Exec(ctx, `SET statement_timeout = 0; SET lock_timeout = 0; SET session_replication_role = replica; SET TimeZone = 'UTC'`)
	return c, err
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// createDatabase は空の DB を作り、DDL を流す。
func createDatabase(ctx context.Context, name, ddlPath string) error {
	admin, err := connect(ctx, env("DB_NAME", "swms"))
	if err != nil {
		return err
	}
	defer admin.Close(ctx)
	if _, err := admin.Exec(ctx, fmt.Sprintf(`DROP DATABASE IF EXISTS %s WITH (FORCE)`, pgx.Identifier{name}.Sanitize())); err != nil {
		return err
	}
	if _, err := admin.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %s`, pgx.Identifier{name}.Sanitize())); err != nil {
		return err
	}
	c, err := connect(ctx, name)
	if err != nil {
		return err
	}
	defer c.Close(ctx)
	ddl, err := os.ReadFile(ddlPath)
	if err != nil {
		return err
	}
	if _, err := c.Exec(ctx, string(ddl)); err != nil {
		return fmt.Errorf("DDL: %w", err)
	}
	_, err = c.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS pg_stat_statements; CREATE EXTENSION IF NOT EXISTS pg_prewarm`)
	return err
}

func numeric2(cents int64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(cents), Exp: -2, Valid: true}
}

func dateOrNil(off int16) any {
	if off == noExpiry {
		return nil
	}
	return day(int(off))
}

func strOrNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// table は1つの表の COPY。rows は1行ずつ値を返し、終わりで nil を返す。
type table struct {
	name string
	cols []string
	rows func(yield func([]any) error) error
}

func copyTable(ctx context.Context, db string, t table) error {
	c, err := connect(ctx, db)
	if err != nil {
		return err
	}
	defer c.Close(ctx)
	start := time.Now()
	ch := make(chan []any, 4096)
	errCh := make(chan error, 1)
	go func() {
		defer close(ch)
		errCh <- t.rows(func(v []any) error {
			select {
			case ch <- v:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	var cur []any
	src := pgx.CopyFromFunc(func() ([]any, error) {
		v, ok := <-ch
		if !ok {
			return nil, nil
		}
		cur = v
		return cur, nil
	})
	n, err := c.CopyFrom(ctx, pgx.Identifier{t.name}, t.cols, src)
	if gerr := <-errCh; err == nil {
		err = gerr
	}
	if err != nil {
		return fmt.Errorf("%s: %w", t.name, err)
	}
	log.Printf("%-24s %10d 行 %6.1f 秒", t.name, n, time.Since(start).Seconds())
	return nil
}

func (d *Data) tables() [][]table {
	created := d0.AddDate(0, 0, -400)
	ts := func(v ...any) []any { return append(v, created, created) }

	masters := []table{
		{"warehouses", []string{"warehouse_code", "warehouse_name", "created_at", "updated_at"}, func(y func([]any) error) error {
			for w := 1; w <= nWarehouses; w++ {
				if err := y(ts(fmt.Sprintf("WH%02d", w), fmt.Sprintf("第%d倉庫", w))); err != nil {
					return err
				}
			}
			return nil
		}},
		{"owners", []string{"owner_code", "owner_name", "created_at", "updated_at"}, func(y func([]any) error) error {
			for o := 1; o <= nOwners; o++ {
				if err := y(ts(fmt.Sprintf("OWN%03d", o), fmt.Sprintf("荷主%03d株式会社", o))); err != nil {
					return err
				}
			}
			return nil
		}},
		{"zones", []string{"warehouse_id", "zone_code", "zone_type", "created_at", "updated_at"}, func(y func([]any) error) error {
			for w := 1; w <= nWarehouses; w++ {
				for z := range zonesPerWh {
					if err := y(ts(int64(w), string(rune('A'+z)), zoneType(z))); err != nil {
						return err
					}
				}
			}
			return nil
		}},
		{"locations", []string{"warehouse_id", "zone_id", "location_code", "location_type", "is_active", "created_at", "updated_at"}, func(y func([]any) error) error {
			for id := 1; id <= nWarehouses*locsPerWh; id++ {
				l := location(id)
				if err := y(ts(int64(l.wh), int64(l.zone), l.code, l.typ, l.active)); err != nil {
					return err
				}
			}
			return nil
		}},
		{"users", []string{"login_id", "password_hash", "user_name", "role", "is_active", "created_at", "updated_at"}, func(y func([]any) error) error {
			for id := 1; id <= len(d.userWhs); id++ {
				login, name, role := userLogin(id)
				if err := y(ts(login, passwordHash, name, role, true)); err != nil {
					return err
				}
			}
			return nil
		}},
		{"user_warehouses", []string{"user_id", "warehouse_id"}, func(y func([]any) error) error {
			for i, whs := range d.userWhs {
				for _, w := range whs {
					if err := y([]any{int64(i + 1), int64(w)}); err != nil {
						return err
					}
				}
			}
			return nil
		}},
		{"items", []string{"owner_id", "sku_code", "item_name", "jan_code", "category_code", "unit_price", "weight_g",
			"lot_managed", "expiry_managed", "status", "version", "created_at", "updated_at"}, func(y func([]any) error) error {
			for i, it := range d.items {
				st := "ACTIVE"
				if !it.active {
					st = "INACTIVE"
				}
				if err := y(ts(int64(it.owner), fmt.Sprintf("SKU-%07d", i+1), it.name, strOrNil(it.jan), it.category,
					numeric2(it.price), it.weight, it.lot, it.exp, st, int32(0))); err != nil {
					return err
				}
			}
			return nil
		}},
		{"inventories", []string{"warehouse_id", "location_id", "owner_id", "item_id", "lot_no", "expiry_date", "status",
			"on_hand_qty", "allocated_qty", "version", "created_at", "updated_at"}, func(y func([]any) error) error {
			for _, v := range d.inv {
				owner := d.items[v.item-1].owner
				if err := y(ts(int64(v.wh), int64(v.loc), int64(owner), int64(v.item), lotNo(v.lot), dateOrNil(v.expiry),
					invStatuses[v.status], int32(v.onHand), int32(0), int32(0))); err != nil {
					return err
				}
			}
			return nil
		}},
	}

	plans := table{"inbound_plans", []string{"warehouse_id", "owner_id", "plan_no", "supplier_name", "planned_date", "status",
		"version", "created_by", "created_at", "updated_at"}, func(y func([]any) error) error {
		for i := range d.nPlans {
			p := d.plan(i)
			if err := y([]any{int64(p.wh), int64(p.owner), p.planNo, p.supplier, p.date, "COMPLETED", int32(2),
				int64(p.createdBy), p.createdAt, p.updatedAt}); err != nil {
				return err
			}
		}
		return nil
	}}
	planLines := table{"inbound_plan_lines", []string{"inbound_plan_id", "line_no", "item_id", "lot_no", "expiry_date",
		"planned_qty", "received_qty"}, func(y func([]any) error) error {
		for i := range d.nPlans {
			for n, l := range d.plan(i).lines {
				var exp any
				if l.expiry != nil {
					exp = *l.expiry
				}
				if err := y([]any{int64(i + 1), int32(n + 1), int64(l.item), l.lot, exp, int32(l.qty), int32(l.qty)}); err != nil {
					return err
				}
			}
		}
		return nil
	}}
	orders := table{"outbound_orders", []string{"warehouse_id", "owner_id", "order_no", "requested_ship_date", "priority",
		"ship_to_name", "ship_to_postal_code", "ship_to_prefecture", "ship_to_address", "ship_to_phone", "status",
		"allocated_at", "shipped_at", "cancelled_at", "version", "created_by", "created_at", "updated_at"}, func(y func([]any) error) error {
		for i := range d.nOrders() {
			o := d.order(i)
			if err := y([]any{int64(o.wh), int64(o.owner), o.orderNo, o.date, int16(o.priority), o.shipTo.name, o.shipTo.postal,
				o.shipTo.pref, o.shipTo.address, o.shipTo.phone, o.status, o.allocatedAt, o.shippedAt, o.cancelledAt,
				int32(o.version), int64(o.createdBy), o.createdAt, o.updatedAt}); err != nil {
				return err
			}
		}
		return nil
	}}
	orderLines := table{"outbound_order_lines", []string{"outbound_order_id", "line_no", "item_id", "ordered_qty",
		"allocated_qty", "shipped_qty"}, func(y func([]any) error) error {
		for i := range d.nOrders() {
			o := d.order(i)
			for n, l := range o.lines {
				done := int32(0)
				if o.status == "SHIPPED" {
					done = int32(l.qty)
				}
				if err := y([]any{int64(i + 1), int32(n + 1), int64(l.item), int32(l.qty), done, done}); err != nil {
					return err
				}
			}
		}
		return nil
	}}
	allocations := table{"allocations", []string{"outbound_order_line_id", "inventory_id", "qty", "created_at"}, func(y func([]any) error) error {
		lineID := int64(0)
		for i := range d.nOrders() {
			o := d.order(i)
			for _, l := range o.lines {
				lineID++
				if o.status != "SHIPPED" {
					continue
				}
				inv := int64(d.invStart[l.item-1][slotOf(o.owner, o.wh)]) + 1
				if err := y([]any{lineID, inv, int32(l.qty), *o.allocatedAt}); err != nil {
					return err
				}
			}
		}
		return nil
	}}
	txns := table{"inventory_transactions", []string{"warehouse_id", "owner_id", "item_id", "location_id", "inventory_id",
		"lot_no", "expiry_date", "txn_type", "qty", "ref_type", "ref_id", "user_id", "occurred_at"}, func(y func([]any) error) error {
		for i := range d.nTxns {
			t := d.txn(i)
			v := d.inv[t.inv-1]
			var ref any
			if t.refID != 0 {
				ref = t.refID
			}
			if err := y([]any{int64(v.wh), int64(d.items[v.item-1].owner), int64(v.item), int64(v.loc), int64(t.inv),
				lotNo(v.lot), dateOrNil(v.expiry), t.typ, int32(t.qty), t.refType, ref, int64(t.user), t.occurredAt}); err != nil {
				return err
			}
		}
		return nil
	}}
	// 1つ目のグループは順番に、ほかは並列に流す
	return [][]table{masters, {plans}, {planLines}, {orders}, {orderLines}, {allocations}, {txns}}
}

// 全員のパスワードは "password"（契約テスト用データと同じハッシュ）
const passwordHash = "$2a$10$6mDk.69cCMvIyLYMOS05o.RfMTfCgj9QRdAEaHq2/bZqcYJRmBdku"

func (d *Data) load(ctx context.Context, db string) error {
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for _, group := range d.tables() {
		wg.Go(func() {
			for _, t := range group {
				if err := copyTable(ctx, db, t); err != nil {
					errs <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		return err
	}
	return nil
}

// finish は整合性チェック用の表を作り、統計情報を取る。
func finish(ctx context.Context, db string) error {
	c, err := connect(ctx, db)
	if err != nil {
		return err
	}
	defer c.Close(ctx)
	steps := []string{
		`CREATE TABLE verify_inventory_snapshot AS SELECT inventory_id, on_hand_qty FROM inventories`,
		`ALTER TABLE verify_inventory_snapshot ADD PRIMARY KEY (inventory_id)`,
		`CREATE TABLE verify_meta AS SELECT coalesce(max(txn_id), 0) AS max_txn_id FROM inventory_transactions`,
		`VACUUM (ANALYZE)`,
	}
	for _, s := range steps {
		start := time.Now()
		if _, err := c.Exec(ctx, s); err != nil {
			return fmt.Errorf("%s: %w", s, err)
		}
		log.Printf("%s（%.1f 秒）", s, time.Since(start).Seconds())
	}
	return nil
}
