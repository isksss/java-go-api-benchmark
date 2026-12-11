// Package handler は API ごとの入出力（認可 → ボディ解析 → 検証 → service 呼び出し）を持つ。
// フレームワークに依存しない。std・gin・echo の各パッケージが Routes を自分のルーターに登録する。
package handler

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
	"github.com/isksss/java-go-api-benchmark/go/internal/validation"
	"github.com/isksss/java-go-api-benchmark/go/internal/web"
)

// Request はフレームワークから渡すリクエストの中身。
type Request struct {
	Ctx       context.Context
	Principal *auth.Principal // 認証不要の API では nil
	PathID    string
	Query     url.Values
	ReadBody  func() ([]byte, error) // ロールの判定のあとで呼ぶ
	Now       time.Time
}

// Func は API の処理。成功時のステータスとボディを返す。
type Func func(r *Request) (int, any, error)

// Route は1つの API。Path の {id} はパスパラメータ。
type Route struct {
	Method string
	Path   string
	Auth   bool
	Handle Func
}

type API struct {
	svc *service.Service
}

func New(svc *service.Service) *API { return &API{svc: svc} }

// Routes は docs/04 の API 一覧。
func (a *API) Routes() []Route {
	return []Route{
		{http.MethodPost, "/api/v1/auth/login", false, a.login},
		{http.MethodGet, "/health", false, a.health},
		{http.MethodGet, "/health/db", false, a.healthDB},
		{http.MethodGet, "/api/v1/items/{id}", true, a.getItem},
		{http.MethodGet, "/api/v1/items", true, a.searchItems},
		{http.MethodPost, "/api/v1/items", true, a.createItem},
		{http.MethodPut, "/api/v1/items/{id}", true, a.updateItem},
		{http.MethodGet, "/api/v1/inventories", true, a.searchInventories},
		{http.MethodGet, "/api/v1/inventories/summary", true, a.inventorySummary},
		{http.MethodGet, "/api/v1/items/{id}/transactions", true, a.transactions},
		{http.MethodPost, "/api/v1/inbound-plans", true, a.createInboundPlan},
		{http.MethodPost, "/api/v1/inbound-plans/{id}/receipts", true, a.receive},
		{http.MethodPost, "/api/v1/inventory-moves", true, a.move},
		{http.MethodPost, "/api/v1/outbound-orders", true, a.createOrder},
		{http.MethodPost, "/api/v1/outbound-orders/bulk", true, a.bulkCreateOrders},
		{http.MethodGet, "/api/v1/outbound-orders/{id}", true, a.getOrder},
		{http.MethodGet, "/api/v1/outbound-orders", true, a.searchOrders},
		{http.MethodPost, "/api/v1/outbound-orders/{id}/allocate", true, a.allocate},
		{http.MethodPost, "/api/v1/outbound-orders/{id}/ship", true, a.ship},
		{http.MethodPost, "/api/v1/outbound-orders/{id}/cancel", true, a.cancel},
	}
}

// decode はボディを読んで dst に入れる（413・MALFORMED_JSON）。
func decode(r *Request, dst any) error {
	body, err := r.ReadBody()
	if err != nil {
		return err
	}
	return validation.Decode(body, dst)
}

func requireWrite(r *Request) error {
	if !r.Principal.CanWrite() {
		return apperr.Forbidden()
	}
	return nil
}

func requireAdmin(r *Request) error {
	if !r.Principal.IsAdmin() {
		return apperr.Forbidden()
	}
	return nil
}

func ok(body any, err error) (int, any, error) {
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, body, nil
}

func created(body any, err error) (int, any, error) {
	if err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, body, nil
}

// ---------------------------------------------------------------

func (a *API) login(r *Request) (int, any, error) {
	var req validation.LoginRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	loginID, password, err := req.Validate()
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.Login(r.Ctx, loginID, password, r.Now))
}

func (a *API) health(*Request) (int, any, error) {
	return http.StatusOK, model.Health{Status: "UP"}, nil
}

func (a *API) healthDB(r *Request) (int, any, error) {
	if err := a.svc.PingDB(r.Ctx); err != nil {
		return http.StatusServiceUnavailable, model.Health{Status: "DOWN"}, nil
	}
	return http.StatusOK, model.Health{Status: "UP"}, nil
}

func (a *API) getItem(r *Request) (int, any, error) {
	id := validation.PathID(r.PathID)
	if id == nil {
		return 0, nil, apperr.NotFound()
	}
	return ok(a.svc.GetItem(r.Ctx, *id))
}

func (a *API) searchItems(r *Request) (int, any, error) {
	f, pg, err := validation.ItemSearch(r.Query)
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.SearchItems(r.Ctx, f, pg))
}

func (a *API) createItem(r *Request) (int, any, error) {
	if err := requireAdmin(r); err != nil {
		return 0, nil, err
	}
	var req validation.ItemCreateRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	in, err := req.Validate(r.Now)
	if err != nil {
		return 0, nil, err
	}
	return created(a.svc.CreateItem(r.Ctx, in))
}

func (a *API) updateItem(r *Request) (int, any, error) {
	if err := requireAdmin(r); err != nil {
		return 0, nil, err
	}
	var req validation.ItemUpdateRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	in, err := req.Validate(r.Now)
	if err != nil {
		return 0, nil, err
	}
	id := validation.PathID(r.PathID)
	if id == nil {
		return 0, nil, apperr.NotFound()
	}
	in.ItemID = *id
	return ok(a.svc.UpdateItem(r.Ctx, in))
}

func (a *API) searchInventories(r *Request) (int, any, error) {
	f, pg, err := validation.InventorySearch(r.Query)
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.SearchInventories(r.Ctx, r.Principal, f, pg))
}

func (a *API) inventorySummary(r *Request) (int, any, error) {
	wh, owner, pg, err := validation.SummarySearch(r.Query)
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.InventorySummary(r.Ctx, r.Principal, wh, owner, pg))
}

func (a *API) transactions(r *Request) (int, any, error) {
	p, err := validation.TransactionSearch(r.Query)
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.Transactions(r.Ctx, r.Principal, validation.PathID(r.PathID), p.WarehouseID, p.From, p.To, p.Paging))
}

func (a *API) createInboundPlan(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	var req validation.InboundPlanRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	in, err := req.Validate(r.Principal.UserID, r.Now)
	if err != nil {
		return 0, nil, err
	}
	return created(a.svc.CreateInboundPlan(r.Ctx, r.Principal, in))
}

func (a *API) receive(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	var req validation.ReceiptRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	lines, err := req.Validate()
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.Receive(r.Ctx, r.Principal, validation.PathID(r.PathID), lines, r.Now))
}

func (a *API) move(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	var req validation.MoveRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	in, err := req.Validate()
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.Move(r.Ctx, r.Principal, in, r.Now))
}

func (a *API) createOrder(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	var req validation.OrderRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	in, err := req.Validate(r.Principal.UserID, r.Now)
	if err != nil {
		return 0, nil, err
	}
	return created(a.svc.CreateOrder(r.Ctx, r.Principal, in))
}

func (a *API) bulkCreateOrders(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	var req validation.BulkOrderRequest
	if err := decode(r, &req); err != nil {
		return 0, nil, err
	}
	orders, err := req.Validate(r.Principal.UserID, r.Now)
	if err != nil {
		return 0, nil, err
	}
	return created(a.svc.BulkCreateOrders(r.Ctx, r.Principal, orders))
}

func (a *API) getOrder(r *Request) (int, any, error) {
	return ok(a.svc.GetOrder(r.Ctx, r.Principal, validation.PathID(r.PathID)))
}

func (a *API) searchOrders(r *Request) (int, any, error) {
	f, pg, err := validation.OrderSearch(r.Query)
	if err != nil {
		return 0, nil, err
	}
	return ok(a.svc.SearchOrders(r.Ctx, r.Principal, f, pg))
}

func (a *API) allocate(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	return ok(a.svc.Allocate(r.Ctx, r.Principal, validation.PathID(r.PathID), r.Now))
}

func (a *API) ship(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	return ok(a.svc.Ship(r.Ctx, r.Principal, validation.PathID(r.PathID), r.Now))
}

func (a *API) cancel(r *Request) (int, any, error) {
	if err := requireWrite(r); err != nil {
		return 0, nil, err
	}
	return ok(a.svc.Cancel(r.Ctx, r.Principal, validation.PathID(r.PathID), r.Now))
}

// Serve は認証（必要な API だけ）をしてから API を処理する。onAuth には認証したユーザーの ID を渡す。
func Serve(rt Route, jwt *auth.JWT, req *Request, authorization string, onAuth func(userID int64)) (int, any, error) {
	if rt.Auth {
		p, err := web.Authenticate(jwt, authorization, req.Now)
		if err != nil {
			return 0, nil, err
		}
		req.Principal = p
		onAuth(p.UserID)
	}
	return rt.Handle(req)
}
