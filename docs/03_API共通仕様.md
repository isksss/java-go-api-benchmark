---
created: "2026-12-10"
tags:
  - spec
---
# 03_API共通仕様

[在庫管理API性能比較](README.md) の仕様書。全APIに共通するルール。目標は **同じリクエストに対して、どの実装も同じステータス・同じJSONを返すこと**。

## HTTP

- HTTP/1.1、keep-alive 有効。HTTP/2・TLS・圧縮（gzip）は使わない
- ベースパス: `/api/v1`（ヘルスチェックのみ `/health`）
- リクエストの `Content-Type` は `application/json`。ボディを持たないAPI（GET、引当・出荷確定・取消）はボディを無視する
- レスポンスの `Content-Type` は `application/json`（`charset` の有無は問わない）
- レスポンスボディ末尾の改行の有無、`Content-Length` と chunked の違いは問わない（契約テストはJSONとして比較する）
- 定義していないパスは `404 NOT_FOUND`、定義済みパスへの未定義メソッドは `405 METHOD_NOT_ALLOWED`（どちらもエラー形式のボディを返す）
- サーバーのタイムアウト: 読み込み 30秒 / 書き込み 30秒 / アイドル 60秒
- リクエストボディの上限: 1 MiB（超えたら `413 PAYLOAD_TOO_LARGE`）

## リクエストID

- リクエストヘッダー `X-Request-Id` があればその値を、なければUUID v4を生成して、レスポンスヘッダー `X-Request-Id` に返す
- アクセスログに出力する

## JSON

- キーは camelCase。**キーの順番は [04_API詳細仕様](04_API詳細仕様.md) に書いた順**
- 値が無いときは **キーを省略せず `null`** を出す。配列が空のときは `[]`
- インデントなし（1行）
- IDは数値。金額（`unitPrice`）は **小数2桁固定の文字列**（例: `"1200.00"`）。リクエストでも文字列で受け取る
- 日付は `"YYYY-MM-DD"`
- 日時は UTC・ミリ秒3桁固定: `"2026-12-10T01:23:45.678Z"`（DBのマイクロ秒は切り捨て）
- 文字列の長さは **Unicodeコードポイント数** で数える（テストデータにサロゲートペアは含めない）
- リクエストの未知のキーは無視する
- 型が違う値（数値の項目に文字列など）や、JSONとして壊れているボディは `400 MALFORMED_JSON`
- 必須項目は「キーが無い」と「`null`」を同じに扱う（どちらも `REQUIRED`）
- 文字列は前後の空白を除去しない（そのまま検証・保存する）。空文字は `REQUIRED` 扱い

## 認証（JWT）

- ログインAPI（`POST /api/v1/auth/login`）とヘルスチェック以外は、すべて `Authorization: Bearer <token>` が必要
- 署名: HS256。鍵は環境変数 `JWT_SECRET`（32バイト以上のASCII文字列）
- ヘッダー: `{"alg":"HS256","typ":"JWT"}`
- クレーム（この順で出力）:

| クレーム | 型 | 内容 |
| --- | --- | --- |
| `iss` | string | 固定値 `"swms"` |
| `sub` | string | ユーザーID（数値を文字列にしたもの） |
| `role` | string | `ADMIN` / `OPERATOR` / `VIEWER` |
| `whs` | number[] | 担当倉庫IDの昇順配列。`ADMIN` は空配列（全倉庫を扱える） |
| `iat` | number | 発行時刻（UNIX秒） |
| `exp` | number | `iat + 3600` |

- 検証: 署名、`alg` が `HS256` であること、`iss` が `swms` であること、`exp` が現在時刻より後であること（猶予なし）
- 失敗したら `401 UNAUTHORIZED`。理由（期限切れ・署名不正など）は区別しない
- 認可のたびにDBへユーザーを問い合わせない（JWTの内容だけで判断する）
- パスワードは bcrypt（コスト10）

## 認可

| 操作 | ADMIN | OPERATOR | VIEWER |
| --- | :---: | :---: | :---: |
| 参照系（GET） | ○ | ○ | ○ |
| 商品の登録・更新 | ○ | × | × |
| 入荷・移動・出荷の更新系 | ○ | ○ | × |

- ロールで許可されていない → `403 FORBIDDEN`
- **倉庫スコープ**: `ADMIN` 以外は、`whs` に含まれない倉庫のデータを扱えない → `403 FORBIDDEN`
  - リクエストに `warehouseId` がある場合（クエリ・ボディ）は、バリデーションの直後に判定する
  - リソースから倉庫がわかる場合（出荷指示詳細など）は、リソースを取得したあとに判定する
- 商品マスタは倉庫に属さないので倉庫スコープの判定はしない

## 判定の順番

エラーが複数当てはまるときは、上にあるものを返す。

1. ルーティング（`404` / `405`）
2. 認証（`401`）
3. ロール（`403`）
4. JSONの解析（`400 MALFORMED_JSON`）、ボディサイズ（`413`）
5. 入力値の検証（`400 VALIDATION_ERROR`）。すべての項目を検証して、まとめて返す
6. リクエストの `warehouseId` による倉庫スコープ（`403`）
7. パスで指定したリソースの存在（`404 NOT_FOUND`）
8. リソースから判明する倉庫スコープ（`403`）
9. ボディで参照しているデータの存在（`422 INVALID_REFERENCE`）
10. 状態・業務ルール（`409` / `422`）

## エラーレスポンス

```json
{"code":"VALIDATION_ERROR","message":"入力値が正しくありません","details":[{"field":"lines[0].plannedQty","reason":"OUT_OF_RANGE"}]}
```

- `details` は項目単位のエラーがないときは `[]`
- `details` は `field` の昇順（文字コード順）、同じ `field` なら `reason` の昇順に並べる
- `field` はリクエストのJSONパス。配列は0始まりの添字（`lines[0].itemId`）。クエリパラメータはその名前
- `message` は下表の固定文言

| HTTP | code | message | 用途 |
| --- | --- | --- | --- |
| 400 | `MALFORMED_JSON` | リクエストの形式が正しくありません | JSONの構文・型の誤り |
| 400 | `VALIDATION_ERROR` | 入力値が正しくありません | 入力値の検証エラー |
| 401 | `UNAUTHORIZED` | 認証に失敗しました | トークンなし・不正、ログイン失敗 |
| 403 | `FORBIDDEN` | 権限がありません | ロール・倉庫スコープ |
| 404 | `NOT_FOUND` | 対象が見つかりません | パスのリソースが無い、未定義パス |
| 405 | `METHOD_NOT_ALLOWED` | 許可されていないメソッドです | |
| 409 | `DUPLICATE` | すでに登録されています | 一意キーの重複 |
| 409 | `VERSION_CONFLICT` | 他の更新と競合しました | 楽観ロック |
| 409 | `INVALID_STATUS` | 現在の状態では実行できません | 状態遷移の誤り |
| 409 | `INSUFFICIENT_STOCK` | 在庫が不足しています | 引当・移動の在庫不足 |
| 409 | `LOCK_TIMEOUT` | 処理が混み合っています | ロック待ちタイムアウト |
| 413 | `PAYLOAD_TOO_LARGE` | リクエストが大きすぎます | |
| 422 | `INVALID_REFERENCE` | 参照先が見つかりません | ボディ内のIDやコードが存在しない |
| 422 | `RULE_VIOLATION` | 業務ルールに違反しています | 数量超過など |
| 500 | `INTERNAL_ERROR` | システムエラーが発生しました | 想定外 |
| 503 | `SERVICE_UNAVAILABLE` | 処理が混み合っています | DB接続待ちタイムアウト、リトライ上限、文のタイムアウト |

### 検証エラーの `reason`

| reason | 条件 |
| --- | --- |
| `REQUIRED` | 必須項目が無い・`null`・空文字 |
| `INVALID_FORMAT` | 正規表現・日付形式・列挙値に合わない |
| `TOO_LONG` | 文字数の上限を超えた |
| `OUT_OF_RANGE` | 数値・件数・期間の範囲外 |
| `DUPLICATE_VALUE` | 配列内で値が重複した |
| `REQUIRED_ONE_OF` | 複数項目のうち1つ以上が必要（`field` は項目名をカンマ区切り） |
| `INVALID_REFERENCE` | 参照先が存在しない（`422` で使用） |
| `RULE_VIOLATION` | 業務ルール違反（`422` で使用） |
| `INSUFFICIENT_STOCK` | 在庫不足（`409` で使用） |

- 1項目に複数の違反があるときは、`REQUIRED` → `INVALID_FORMAT` → `TOO_LONG` → `OUT_OF_RANGE` の順で **最初の1つだけ** を返す
- 正規表現と文字数の両方に違反したら `INVALID_FORMAT` を返す（上の順番どおり）

## ページング

- クエリ: `page`（1始まり、既定 1、範囲 1〜10000）、`size`（既定 50、範囲 1〜200）
- レスポンス:

```json
{"items":[],"page":1,"size":50,"totalCount":0}
```

- `totalCount` は条件に合う全件数。件数を数えてから明細を取得する。件数が0、または `(page-1)*size >= totalCount` のときは明細の取得を省略して `items: []` を返す

## トランザクションとロック

- 分離レベル: READ COMMITTED（PostgreSQLの既定）
- 更新系APIは **1リクエスト = 1トランザクション**
- 行ロックを取るときは **主キーの昇順** で取る（デッドロック防止）。手順は [04_API詳細仕様](04_API詳細仕様.md) と [05_標準SQL](05_標準SQL.md) に従う
- DB側の設定（接続ユーザーに設定する）: `statement_timeout = 10s`、`lock_timeout = 5s`
- DBエラーの扱い:

| SQLSTATE | 内容 | 扱い |
| --- | --- | --- |
| `40P01` | デッドロック | トランザクション全体を最初からやり直す。**合計3回** 試して失敗したら `503` |
| `23505` | 一意制約違反 | 想定した重複なら `409 DUPLICATE`。在庫行の同時作成で起きた場合はデッドロックと同じくやり直す |
| `55P03` | ロック待ちタイムアウト | `409 LOCK_TIMEOUT` |
| `57014` | 文のタイムアウト | `503 SERVICE_UNAVAILABLE` |

- やり直しの間に待ち時間は入れない
- DB接続の取得待ちタイムアウトは5秒。超えたら `503 SERVICE_UNAVAILABLE`

## ログ

- アクセスログを **1リクエスト1行のJSON** で標準出力に出す。項目と順番:

```json
{"ts":"2026-12-10T01:23:45.678Z","level":"INFO","requestId":"...","method":"GET","path":"/api/v1/items/1","status":200,"durationMs":3,"userId":12}
```

- `path` はクエリ文字列を含まない。`userId` は未認証なら `null`
- アプリのログは `WARN` 以上のみ出す（`5xx` のときはスタックトレースを含めて `ERROR`）
- SQLのログは出さない

## ヘルスチェック

- `GET /health` → `200 {"status":"UP"}`（DBに接続しない）
- `GET /health/db` → `SELECT 1` が成功したら `200 {"status":"UP"}`、失敗したら `503 {"status":"DOWN"}`

## 未決事項

- なし

## 関連

- [04_API詳細仕様](04_API詳細仕様.md)
- [06_実装バリエーションと実装ルール](06_実装バリエーションと実装ルール.md)
