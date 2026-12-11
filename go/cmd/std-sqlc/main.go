// G-STD-SQLC: 標準 net/http + sqlc + pgx
package main

import (
	"github.com/isksss/java-go-api-benchmark/go/internal/app"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler/std"
	"github.com/isksss/java-go-api-benchmark/go/internal/repository/sqlcrepo"
)

func main() { app.Run(sqlcrepo.OpenStore, std.New) }
