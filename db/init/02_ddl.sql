-- =========================================================
-- マスタ
-- =========================================================
CREATE TABLE warehouses (
  warehouse_id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  warehouse_code varchar(10)  NOT NULL,
  warehouse_name varchar(100) NOT NULL,
  created_at     timestamptz  NOT NULL DEFAULT now(),
  updated_at     timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT uq_warehouses_code UNIQUE (warehouse_code)
);

CREATE TABLE owners (
  owner_id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  owner_code varchar(10)  NOT NULL,
  owner_name varchar(100) NOT NULL,
  created_at timestamptz  NOT NULL DEFAULT now(),
  updated_at timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT uq_owners_code UNIQUE (owner_code)
);

CREATE TABLE zones (
  zone_id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  warehouse_id bigint      NOT NULL REFERENCES warehouses (warehouse_id),
  zone_code    varchar(10) NOT NULL,
  zone_type    varchar(10) NOT NULL CHECK (zone_type IN ('AMBIENT', 'CHILLED', 'FROZEN')),
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_zones_code UNIQUE (warehouse_id, zone_code)
);

CREATE TABLE locations (
  location_id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  warehouse_id  bigint      NOT NULL REFERENCES warehouses (warehouse_id),
  zone_id       bigint      NOT NULL REFERENCES zones (zone_id),
  location_code varchar(20) NOT NULL,  -- 例: A-01-02-03（ゾーン-列-連-段）
  location_type varchar(10) NOT NULL CHECK (location_type IN ('PICK', 'RESERVE', 'INBOUND', 'OUTBOUND')),
  is_active     boolean     NOT NULL DEFAULT true,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_locations_code UNIQUE (warehouse_id, location_code)
);
CREATE INDEX ix_locations_zone ON locations (zone_id);

CREATE TABLE users (
  user_id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  login_id      varchar(50)  NOT NULL,
  password_hash varchar(100) NOT NULL,  -- bcrypt（$2a$10$...）
  user_name     varchar(100) NOT NULL,
  role          varchar(10)  NOT NULL CHECK (role IN ('ADMIN', 'OPERATOR', 'VIEWER')),
  is_active     boolean      NOT NULL DEFAULT true,
  created_at    timestamptz  NOT NULL DEFAULT now(),
  updated_at    timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT uq_users_login UNIQUE (login_id)
);

CREATE TABLE user_warehouses (
  user_id      bigint NOT NULL REFERENCES users (user_id),
  warehouse_id bigint NOT NULL REFERENCES warehouses (warehouse_id),
  PRIMARY KEY (user_id, warehouse_id)
);

CREATE TABLE items (
  item_id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  owner_id       bigint        NOT NULL REFERENCES owners (owner_id),
  sku_code       varchar(30)   NOT NULL,
  item_name      varchar(200)  NOT NULL,
  jan_code       char(13),
  category_code  varchar(10)   NOT NULL,
  unit_price     numeric(12,2) NOT NULL CHECK (unit_price >= 0),
  weight_g       integer       NOT NULL CHECK (weight_g >= 0),
  lot_managed    boolean       NOT NULL,
  expiry_managed boolean       NOT NULL,
  status         varchar(10)   NOT NULL CHECK (status IN ('ACTIVE', 'INACTIVE')),
  version        integer       NOT NULL DEFAULT 0,
  created_at     timestamptz   NOT NULL DEFAULT now(),
  updated_at     timestamptz   NOT NULL DEFAULT now(),
  CONSTRAINT uq_items_sku UNIQUE (owner_id, sku_code)
);

-- =========================================================
-- 在庫
-- =========================================================
CREATE TABLE inventories (
  inventory_id  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  warehouse_id  bigint      NOT NULL REFERENCES warehouses (warehouse_id),
  location_id   bigint      NOT NULL REFERENCES locations (location_id),
  owner_id      bigint      NOT NULL REFERENCES owners (owner_id),
  item_id       bigint      NOT NULL REFERENCES items (item_id),
  lot_no        varchar(20) NOT NULL DEFAULT '',
  expiry_date   date,
  status        varchar(10) NOT NULL CHECK (status IN ('AVAILABLE', 'HOLD', 'DAMAGED')),
  on_hand_qty   integer     NOT NULL CHECK (on_hand_qty >= 0),
  allocated_qty integer     NOT NULL DEFAULT 0 CHECK (allocated_qty >= 0),
  version       integer     NOT NULL DEFAULT 0,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_inventories_alloc CHECK (allocated_qty <= on_hand_qty),
  CONSTRAINT uq_inventories_key UNIQUE NULLS NOT DISTINCT
    (location_id, owner_id, item_id, lot_no, expiry_date, status)
);
CREATE INDEX ix_inventories_whs_owner_item ON inventories (warehouse_id, owner_id, item_id);
CREATE INDEX ix_inventories_item ON inventories (item_id);

-- 受払履歴（外部キーなし）
CREATE TABLE inventory_transactions (
  txn_id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  warehouse_id bigint      NOT NULL,
  owner_id     bigint      NOT NULL,
  item_id      bigint      NOT NULL,
  location_id  bigint      NOT NULL,
  inventory_id bigint      NOT NULL,
  lot_no       varchar(20) NOT NULL,
  expiry_date  date,
  txn_type     varchar(10) NOT NULL CHECK (txn_type IN ('RECEIVE', 'SHIP', 'MOVE_OUT', 'MOVE_IN', 'ADJUST')),
  qty          integer     NOT NULL CHECK (qty <> 0),  -- 増加は正、減少は負
  ref_type     varchar(20) CHECK (ref_type IN ('INBOUND_PLAN', 'OUTBOUND_ORDER', 'INVENTORY_MOVE', 'ADJUST')),
  ref_id       bigint,
  user_id      bigint      NOT NULL,
  occurred_at  timestamptz NOT NULL
);
CREATE INDEX ix_txn_item_whs_time ON inventory_transactions (item_id, warehouse_id, occurred_at DESC, txn_id DESC);

-- =========================================================
-- 入荷
-- =========================================================
CREATE TABLE inbound_plans (
  inbound_plan_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  warehouse_id    bigint       NOT NULL REFERENCES warehouses (warehouse_id),
  owner_id        bigint       NOT NULL REFERENCES owners (owner_id),
  plan_no         varchar(20)  NOT NULL,
  supplier_name   varchar(100) NOT NULL,
  planned_date    date         NOT NULL,
  status          varchar(10)  NOT NULL CHECK (status IN ('PLANNED', 'RECEIVING', 'COMPLETED', 'CANCELLED')),
  version         integer      NOT NULL DEFAULT 0,
  created_by      bigint       NOT NULL REFERENCES users (user_id),
  created_at      timestamptz  NOT NULL DEFAULT now(),
  updated_at      timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT uq_inbound_plans_no UNIQUE (owner_id, plan_no)
);
CREATE INDEX ix_inbound_plans_whs_date ON inbound_plans (warehouse_id, planned_date);

CREATE TABLE inbound_plan_lines (
  inbound_plan_line_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  inbound_plan_id      bigint      NOT NULL REFERENCES inbound_plans (inbound_plan_id),
  line_no              integer     NOT NULL,
  item_id              bigint      NOT NULL REFERENCES items (item_id),
  lot_no               varchar(20) NOT NULL DEFAULT '',
  expiry_date          date,
  planned_qty          integer     NOT NULL CHECK (planned_qty > 0),
  received_qty         integer     NOT NULL DEFAULT 0 CHECK (received_qty >= 0),
  CONSTRAINT ck_inbound_lines_qty CHECK (received_qty <= planned_qty),
  CONSTRAINT uq_inbound_lines_no UNIQUE (inbound_plan_id, line_no)
);

-- =========================================================
-- 出荷
-- =========================================================
CREATE TABLE outbound_orders (
  outbound_order_id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  warehouse_id        bigint       NOT NULL REFERENCES warehouses (warehouse_id),
  owner_id            bigint       NOT NULL REFERENCES owners (owner_id),
  order_no            varchar(30)  NOT NULL,
  requested_ship_date date         NOT NULL,
  priority            smallint     NOT NULL CHECK (priority BETWEEN 1 AND 9),
  ship_to_name        varchar(100) NOT NULL,
  ship_to_postal_code char(7)      NOT NULL,
  ship_to_prefecture  varchar(10)  NOT NULL,
  ship_to_address     varchar(200) NOT NULL,
  ship_to_phone       varchar(15)  NOT NULL,
  status              varchar(10)  NOT NULL CHECK (status IN ('RECEIVED', 'ALLOCATED', 'SHIPPED', 'CANCELLED')),
  allocated_at        timestamptz,
  shipped_at          timestamptz,
  cancelled_at        timestamptz,
  version             integer      NOT NULL DEFAULT 0,
  created_by          bigint       NOT NULL REFERENCES users (user_id),
  created_at          timestamptz  NOT NULL DEFAULT now(),
  updated_at          timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT uq_outbound_orders_no UNIQUE (owner_id, order_no)
);
CREATE INDEX ix_outbound_orders_whs_date ON outbound_orders (warehouse_id, requested_ship_date, priority, outbound_order_id);

CREATE TABLE outbound_order_lines (
  outbound_order_line_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  outbound_order_id      bigint  NOT NULL REFERENCES outbound_orders (outbound_order_id),
  line_no                integer NOT NULL,
  item_id                bigint  NOT NULL REFERENCES items (item_id),
  ordered_qty            integer NOT NULL CHECK (ordered_qty > 0),
  allocated_qty          integer NOT NULL DEFAULT 0 CHECK (allocated_qty >= 0),
  shipped_qty            integer NOT NULL DEFAULT 0 CHECK (shipped_qty >= 0),
  CONSTRAINT uq_outbound_lines_no UNIQUE (outbound_order_id, line_no)
);

CREATE TABLE allocations (
  allocation_id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  outbound_order_line_id bigint      NOT NULL REFERENCES outbound_order_lines (outbound_order_line_id),
  inventory_id           bigint      NOT NULL REFERENCES inventories (inventory_id),
  qty                    integer     NOT NULL CHECK (qty > 0),
  created_at             timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_allocations_line ON allocations (outbound_order_line_id);
CREATE INDEX ix_allocations_inventory ON allocations (inventory_id);
