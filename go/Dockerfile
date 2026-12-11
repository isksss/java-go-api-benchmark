# Go の6実装を1つの Dockerfile でビルドする。CMD_NAME で実装を選ぶ。
#   docker build --build-arg CMD_NAME=std-sqlc -t swms-g-std-sqlc go/
# docs/06: 静的リンク（CGO_ENABLED=0）、distroless（static）で直接実行する。
FROM golang:1.27.5 AS build
ARG CMD_NAME
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN test -n "$CMD_NAME" && CGO_ENABLED=0 go build -trimpath -o /out/app ./cmd/$CMD_NAME

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
ENV TZ=UTC PORT=8080
EXPOSE 8080
ENTRYPOINT ["/app"]
