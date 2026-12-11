// G-STD-GORM: std + GORM + pgx（database/sql 経由）
package main

import (
	"github.com/isksss/java-go-api-benchmark/go/internal/app"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler/std"
	"github.com/isksss/java-go-api-benchmark/go/internal/repository/gormrepo"
)

func main() { app.Run(gormrepo.OpenStore, std.New) }
