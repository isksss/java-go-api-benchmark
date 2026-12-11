// G-GIN-SQLC: gin + sqlc + pgx
package main

import (
	"github.com/isksss/java-go-api-benchmark/go/internal/app"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler/ginh"
	"github.com/isksss/java-go-api-benchmark/go/internal/repository/sqlcrepo"
)

func main() { app.Run(sqlcrepo.OpenStore, ginh.New) }
