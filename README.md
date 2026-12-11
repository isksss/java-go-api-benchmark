# java-go-api-benchmark

Java（Spring Boot）と Go（標準 `net/http` / Gin / Echo）で、同じ仕様の在庫管理APIサーバーを作り、性能を比較します。

## 比較する実装

| ID | 言語 | Webフレームワーク | DBアクセス |
| --- | --- | --- | --- |
| `J-JDBC` | Java | Spring MVC + 仮想スレッド | JdbcClient |
| `J-JPA` | Java | Spring MVC + 仮想スレッド | Spring Data JPA |
| `G-STD-SQLC` | Go | `net/http` | sqlc + pgx |
| `G-GIN-SQLC` | Go | Gin | sqlc + pgx |
| `G-ECHO-SQLC` | Go | Echo | sqlc + pgx |
| `G-STD-GORM` | Go | `net/http` | GORM |
| `G-GIN-GORM` | Go | Gin | GORM |
| `G-ECHO-GORM` | Go | Echo | GORM |

DBはすべて PostgreSQL で、スキーマとデータは共通です。

## 仕様書

[docs/](docs/README.md) にあります。システムの仕様と、性能を比べる方法をまとめています。

## ディレクトリ構成

| ディレクトリ | 中身 |
| --- | --- |
| `docs/` | 仕様書 |
| `db/` | DDL、契約テスト用の小さいデータ |
| `java/` | Javaの実装（`J-JDBC`・`J-JPA`） |
| `go/` | Goの実装（6種） |
| `contract-test/` | 全実装に流す契約テスト |
| `datagen/` | 性能計測用のデータと、負荷試験のパラメーターを作るプログラム |
| `load/` | k6のシナリオ |
| `scripts/` | ローカルでの契約テスト・負荷試験 |
| `infra/` | AWS の計測環境（Terraform）と計測スクリプト（[infra/README.md](infra/README.md)） |
| `results/` | 計測結果 |

## 状況

- [x] 仕様と検証方法を決める
- [ ] 契約テストを作る
- [ ] 8種の実装を作る
- [ ] テストデータと負荷試験を作る
- [ ] 計測して結果をまとめる
