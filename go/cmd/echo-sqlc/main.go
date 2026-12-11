// G-ECHO-SQLC: echo + sqlc + pgx
package main

import (
	"github.com/isksss/java-go-api-benchmark/go/internal/app"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler/echoh"
	"github.com/isksss/java-go-api-benchmark/go/internal/repository/sqlcrepo"
)

func main() { app.Run(sqlcrepo.OpenStore, echoh.New) }
