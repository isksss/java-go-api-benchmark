// 在庫管理APIの負荷試験（docs/08_性能比較検証方法.md）。1回の実行 = 一定レートの1段階。
// 段階増加・DBの初期化・整合性チェックは scripts/loadtest.sh が行う。
//
// 環境変数:
//   BASE_URL   既定 http://localhost:8080
//   PARAMS     パラメーターファイルのディレクトリ（既定 ../data/params）
//   MODE       mixed（S0・S2 の混合負荷）| single（S1 の API 単体）| lock（S7）
//   API        MODE=single のときの API（A02 A01 A04 A05 A08 A09 A10 A16 A17 A14 A18 A13）
//   RATE       総リクエストレート（req/s）。mixed は 1,000リクエストあたりの内訳で各処理に分ける
//   DURATION   秒。先頭の WARMUP 秒は phase=warm として集計から外す
//   WARMUP     秒（既定 30）
//   RUN_ID     登録する番号（LT{RUN_ID}-{VU}-{連番}）に使う。実行ごとに変える（英大文字・数字6文字）
//   UPDATE_OFFSET / ALLOCATE_OFFSET  A07・A18 の行の開始位置（DB を作り直すまで行を使い回さないため）
//   SUMMARY    結果（JSON）の出力先
import http from 'k6/http';
import exec from 'k6/execution';
import { SharedArray } from 'k6/data';
import { Counter } from 'k6/metrics';

const BASE = __ENV.BASE_URL || 'http://localhost:8080';
const PARAMS = __ENV.PARAMS || '../data/params';
const MODE = __ENV.MODE || 'mixed';
const RATE = Number(__ENV.RATE || 100);
const DURATION = Number(__ENV.DURATION || 180);
const WARMUP = Number(__ENV.WARMUP || 30);
const RUN_ID = (__ENV.RUN_ID || 'LOCAL0').slice(0, 6);
const UPDATE_OFFSET = Number(__ENV.UPDATE_OFFSET || 0);
const ALLOCATE_OFFSET = Number(__ENV.ALLOCATE_OFFSET || 0);
const MAX_VUS = 5000;

// ---------------------------------------------------------------
// パラメーターファイル（カンマ区切り。値にカンマは入れていない）
// ---------------------------------------------------------------

function csv(name) {
  return new SharedArray(name, () => {
    const lines = open(`${PARAMS}/${name}`).split('\n').filter((l) => l !== '');
    const head = lines[0].split(',');
    return lines.slice(1).map((l) => {
      const v = l.split(',');
      const o = {};
      head.forEach((h, i) => { o[h] = v[i] || ''; });
      return o;
    });
  });
}

const files = {
  users: csv('users.csv'),
  itemReads: csv('item_reads.csv'),
  itemSearches: csv('item_searches.csv'),
  inventorySearches: csv('inventory_searches.csv'),
  summaries: csv('summaries.csv'),
  orderSearches: csv('order_searches.csv'),
  orderReads: csv('order_reads.csv'),
  newOrders: csv('new_orders.csv'),
  bulkOrders: csv('bulk_orders.csv'),
  newInbounds: csv('new_inbounds.csv'),
  moves: csv('moves.csv'),
  itemUpdates: csv('item_updates.csv'),
  allocateOrders: csv('allocate_orders.csv'),
  lockOrders: csv('lock_orders.csv'),
};

// 各ファイルを先頭から順番に使う（シナリオの反復番号で行を決める）
function next(file, offset = 0) {
  return file[(offset + exec.scenario.iterationInTest) % file.length];
}

// ---------------------------------------------------------------
// 混合負荷の内訳（1,000リクエストあたりの反復回数）
// ---------------------------------------------------------------

const MIX = {
  a08: 250, a04: 150, a16: 100, a05: 80, a17: 50, a10: 50, a09: 40,
  ship: 60, cancel: 10, inbound: 20, a13: 18, a07: 10, a15: 2,
};

const created = new Counter('swms_created_orders');
const createdPlans = new Counter('swms_created_plans');

function scenario(fn, iterationsPer1000) {
  // rate / timeUnit で小数のレートも表す（R × 反復回数 / 1000 反復/秒）
  const share = iterationsPer1000 / 1000;
  return {
    executor: 'constant-arrival-rate',
    exec: fn,
    rate: Math.max(1, Math.round(RATE * iterationsPer1000)),
    timeUnit: '1000s',
    duration: `${DURATION}s`,
    preAllocatedVUs: Math.max(5, Math.ceil(RATE * share * 0.3)),
    maxVUs: Math.max(20, Math.ceil(MAX_VUS * share)),
  };
}

function buildScenarios() {
  if (MODE === 'mixed') {
    const s = {};
    for (const [k, v] of Object.entries(MIX)) s[k] = scenario(k, v);
    return s;
  }
  if (MODE === 'lock') return { lock: scenario('lockFlow', 1000) };
  const fn = { A02: 'a02', A01: 'a01', A04: 'a04', A05: 'a05', A08: 'a08', A09: 'a09', A10: 'a10', A16: 'a16',
    A17: 'a17', A14: 'a14', A18: 'a18', A13: 'a13' }[__ENV.API];
  if (!fn) throw new Error(`API が不正: ${__ENV.API}`);
  return { [fn]: scenario(fn, 1000) };
}

// SLO（docs/08）: 全体 p99 ≤ 200ms・エラー率 < 0.1%、API ごとに p99 ≤ 500ms（A01 は 1,000ms）
const APIS = MODE === 'single' ? [__ENV.API]
  : MODE === 'lock' ? ['A14', 'A18', 'A19']
    : ['A04', 'A05', 'A07', 'A08', 'A09', 'A10', 'A11', 'A12', 'A13', 'A14', 'A15', 'A16', 'A17', 'A18', 'A19', 'A20'];
const thresholds = {
  'http_req_duration{phase:measure}': ['p(99)<=200'],
  'http_req_failed{phase:measure}': ['rate<0.001'],
  dropped_iterations: ['count>=0'],
  'http_reqs{phase:measure}': ['count>=0'],
};
// A07・A18 の使った行数（scripts/loadtest.sh が次の段階の開始位置にする）と、登録件数
thresholds['iterations{scenario:a07}'] = ['count>=0'];
thresholds['iterations{scenario:a18}'] = ['count>=0'];
thresholds.swms_created_orders = ['count>=0'];
thresholds.swms_created_plans = ['count>=0'];
for (const a of APIS) {
  thresholds[`http_req_duration{phase:measure,api:${a}}`] = [`p(99)<=${a === 'A01' ? 1000 : 500}`];
  thresholds[`http_req_failed{phase:measure,api:${a}}`] = ['rate>=0'];
}

export const options = {
  scenarios: buildScenarios(),
  thresholds,
  setupTimeout: '5m',
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(99)', 'p(99.9)', 'count'],
  discardResponseBodies: false,
  insecureSkipTLSVerify: true,
  // クライアントのタイムアウトは10秒（params.timeout で指定）
};

// ---------------------------------------------------------------
// ログイン（setup で全員分。集計しない）
// ---------------------------------------------------------------

export function setup() {
  const tokens = {};
  const users = files.users;
  for (let i = 0; i < users.length; i += 50) {
    const reqs = users.slice(i, i + 50).map((u) => ({
      method: 'POST', url: `${BASE}/api/v1/auth/login`,
      body: JSON.stringify({ loginId: u.loginId, password: 'password' }),
      params: { headers: { 'Content-Type': 'application/json' }, tags: { api: 'setup' } },
    }));
    const res = http.batch(reqs);
    res.forEach((r, k) => {
      if (r.status !== 200) throw new Error(`ログイン失敗 ${users[i + k].loginId}: ${r.status}`);
      tokens[users[i + k].loginId] = r.json('accessToken');
    });
  }
  return { tokens, start: Date.now() };
}

// ---------------------------------------------------------------
// リクエスト
// ---------------------------------------------------------------

function tag() {
  const phase = (Date.now() - exec.scenario.startTime) / 1000 < WARMUP ? 'warm' : 'measure';
  exec.vu.metrics.tags.phase = phase;
}

function req(data, login, method, path, api, expected, body) {
  const headers = { Authorization: `Bearer ${data.tokens[login]}` };
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const r = http.request(method, `${BASE}${path}`, body === undefined ? null : JSON.stringify(body), {
    headers, tags: { api, name: api }, timeout: '10s', responseCallback: http.expectedStatuses(expected),
  });
  return r.status === expected ? r : null;
}

const SHIP_TO = { name: '負荷 太郎', postalCode: '1000001', prefecture: '東京都', address: '千代田区千代田1-1', phone: '03-0000-0000' };
const counters = {}; // VU ごとの連番

function orderNo() {
  const vu = exec.vu.idInTest;
  counters.order = (counters.order || 0) + 1;
  return `LT${RUN_ID}-${vu}-${counters.order}`;
}

function orderBody(row) {
  return {
    warehouseId: Number(row.warehouseId), ownerId: Number(row.ownerId), orderNo: orderNo(),
    requestedShipDate: row.requestedShipDate, priority: Number(row.priority), shipTo: SHIP_TO,
    lines: row.lines.split('|').map((l, i) => {
      const [itemId, qty] = l.split(':');
      return { lineNo: i + 1, itemId: Number(itemId), orderedQty: Number(qty) };
    }),
  };
}

// 参照系
export function a02() { tag(); http.get(`${BASE}/health`, { tags: { api: 'A02', name: 'A02' }, timeout: '10s' }); }

export function a01() {
  tag();
  const u = next(files.users);
  http.post(`${BASE}/api/v1/auth/login`, JSON.stringify({ loginId: u.loginId, password: 'password' }),
    { headers: { 'Content-Type': 'application/json' }, tags: { api: 'A01', name: 'A01' }, timeout: '10s' });
}

export function a04(data) {
  tag();
  const r = next(files.itemReads);
  req(data, r.loginId, 'GET', `/api/v1/items/${r.itemId}`, 'A04', 200);
}

export function a05(data) {
  tag();
  const r = next(files.itemSearches);
  req(data, r.loginId, 'GET', `/api/v1/items?ownerId=${r.ownerId}&keyword=${encodeURIComponent(r.keyword)}`, 'A05', 200);
}

export function a08(data) {
  tag();
  const r = next(files.inventorySearches);
  let q = `warehouseId=${r.warehouseId}`;
  if (r.itemId) q += `&itemId=${r.itemId}`;
  if (r.locationCode) q += `&locationCode=${r.locationCode}`;
  if (r.ownerId) q += `&ownerId=${r.ownerId}&status=${r.status}`;
  req(data, r.loginId, 'GET', `/api/v1/inventories?${q}`, 'A08', 200);
}

export function a09(data) {
  tag();
  const r = next(files.summaries);
  req(data, r.loginId, 'GET', `/api/v1/inventories/summary?warehouseId=${r.warehouseId}&ownerId=${r.ownerId}&page=${r.page}`, 'A09', 200);
}

export function a10(data) {
  tag();
  const r = next(files.itemReads);
  req(data, r.loginId, 'GET', `/api/v1/items/${r.itemId}/transactions?warehouseId=${r.warehouseId}&from=${r.from}&to=${r.to}`, 'A10', 200);
}

export function a16(data) {
  tag();
  const r = next(files.orderReads);
  req(data, r.loginId, 'GET', `/api/v1/outbound-orders/${r.outboundOrderId}`, 'A16', 200);
}

export function a17(data) {
  tag();
  const r = next(files.orderSearches);
  let q = `warehouseId=${r.warehouseId}&shipDateFrom=${r.shipDateFrom}&shipDateTo=${r.shipDateTo}`;
  if (r.ownerId) q += `&ownerId=${r.ownerId}`;
  if (r.status) q += `&status=${r.status}`;
  req(data, r.loginId, 'GET', `/api/v1/outbound-orders?${q}`, 'A17', 200);
}

// 更新系
function createOrder(data, row) {
  const r = req(data, row.loginId, 'POST', '/api/v1/outbound-orders', 'A14', 201, orderBody(row));
  if (!r) return null;
  created.add(1);
  return r.json('outboundOrderId');
}

export function a14(data) { tag(); createOrder(data, next(files.newOrders)); }

export function a18(data) {
  tag();
  const r = next(files.allocateOrders, ALLOCATE_OFFSET);
  req(data, r.loginId, 'POST', `/api/v1/outbound-orders/${r.outboundOrderId}/allocate`, 'A18', 200);
}

function shipFlow(data, row, last) {
  const id = createOrder(data, row);
  if (id === null) return;
  if (!req(data, row.loginId, 'POST', `/api/v1/outbound-orders/${id}/allocate`, 'A18', 200)) return;
  req(data, row.loginId, 'POST', `/api/v1/outbound-orders/${id}/${last}`, last === 'ship' ? 'A19' : 'A20', 200);
}

export function ship(data) { tag(); shipFlow(data, next(files.newOrders), 'ship'); }
export function cancel(data) { tag(); shipFlow(data, next(files.newOrders, files.newOrders.length / 2), 'cancel'); }
export function lockFlow(data) { tag(); shipFlow(data, next(files.lockOrders), 'ship'); }

export function inbound(data) {
  tag();
  const row = next(files.newInbounds);
  counters.plan = (counters.plan || 0) + 1;
  const lines = row.lines.split('|').map((l, i) => {
    const [itemId, qty, lotNo, expiryDate, locationCode] = l.split(':');
    return { lineNo: i + 1, itemId: Number(itemId), lotNo: lotNo || undefined, expiryDate: expiryDate || undefined,
      plannedQty: Number(qty), locationCode };
  });
  const r = req(data, row.loginId, 'POST', '/api/v1/inbound-plans', 'A11', 201, {
    warehouseId: Number(row.warehouseId), ownerId: Number(row.ownerId),
    planNo: `LT${RUN_ID}-${exec.vu.idInTest}-${counters.plan}`, supplierName: row.supplierName, plannedDate: row.plannedDate,
    lines: lines.map(({ locationCode, ...l }) => l),
  });
  if (!r) return;
  createdPlans.add(1);
  req(data, row.loginId, 'POST', `/api/v1/inbound-plans/${r.json('inboundPlanId')}/receipts`, 'A12', 200, {
    lines: lines.map((l) => ({ lineNo: l.lineNo, qty: l.plannedQty, locationCode: l.locationCode })),
  });
}

export function a13(data) {
  tag();
  const r = next(files.moves);
  req(data, r.loginId, 'POST', '/api/v1/inventory-moves', 'A13', 200,
    { inventoryId: Number(r.inventoryId), toLocationCode: r.toLocationCode, qty: Number(r.qty) });
}

export function a07(data) {
  tag();
  const r = next(files.itemUpdates, UPDATE_OFFSET);
  const admin = files.users[exec.vu.idInTest % 10].loginId; // admin0001〜admin0010
  req(data, admin, 'PUT', `/api/v1/items/${r.itemId}`, 'A07', 200, {
    itemName: r.itemName, janCode: r.janCode || null, categoryCode: r.categoryCode, unitPrice: r.unitPrice,
    weightG: Number(r.weightG), status: 'ACTIVE', version: 0,
  });
}

export function a15(data) {
  tag();
  const batch = exec.scenario.iterationInTest % (files.bulkOrders.length / 100);
  const rows = files.bulkOrders.slice(batch * 100, batch * 100 + 100);
  const r = req(data, rows[0].loginId, 'POST', '/api/v1/outbound-orders/bulk', 'A15', 201, { orders: rows.map(orderBody) });
  if (r) created.add(100);
}

export function handleSummary(data) {
  const out = {};
  if (__ENV.SUMMARY) out[__ENV.SUMMARY] = JSON.stringify(data, null, 1);
  return out;
}
