-- 接続ユーザーの設定（docs/03_API共通仕様.md・docs/08_性能比較検証方法.md）
ALTER ROLE swms SET statement_timeout = '10s';
ALTER ROLE swms SET lock_timeout = '5s';
ALTER ROLE swms SET "TimeZone" = 'UTC';

CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
