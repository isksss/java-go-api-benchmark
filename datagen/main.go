// Command datagen は docs/07 の large データセットと負荷試験のパラメーターファイルを作る。
//
//	go run . -scale 1 -db swms_large -params ../data/params
//
// 乱数のシードは 20261210 に固定。-scale で件数を縮められる（1 = 仕様どおり。マスタの件数は変えない）。
package main

import (
	"context"
	"flag"
	"log"
	"time"
)

func main() {
	scale := flag.Float64("scale", 1, "件数の倍率（1 = docs/07 の large）")
	db := flag.String("db", "swms_large", "投入先の DB 名（作り直す）")
	ddl := flag.String("ddl", "../db/init/02_ddl.sql", "DDL のファイル")
	paramsDir := flag.String("params", "../data/params", "パラメーターファイルの出力先")
	skipLoad := flag.Bool("params-only", false, "DB には投入せず、パラメーターファイルだけ作る")
	flag.Parse()
	log.SetFlags(log.Ltime)

	start := time.Now()
	d := build(*scale)
	log.Printf("モデル: 商品 %d、在庫 %d、入荷予定 %d、出荷指示 %d、受払 %d（%.1f 秒）",
		len(d.items), len(d.inv), d.nPlans, d.nOrders(), d.nTxns, time.Since(start).Seconds())

	if err := writeParams(d, *paramsDir); err != nil {
		log.Fatal(err)
	}
	log.Printf("パラメーターファイル: %s", *paramsDir)
	if *skipLoad {
		return
	}
	ctx := context.Background()
	if err := createDatabase(ctx, *db, *ddl); err != nil {
		log.Fatal(err)
	}
	if err := d.load(ctx, *db); err != nil {
		log.Fatal(err)
	}
	if err := finish(ctx, *db); err != nil {
		log.Fatal(err)
	}
	log.Printf("完了（%.1f 分）", time.Since(start).Minutes())
}
