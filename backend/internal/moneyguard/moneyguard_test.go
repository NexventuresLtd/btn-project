package moneyguard

import (
	"encoding/json"
	"testing"
)

func filter(t *testing.T, rel, in string) map[string]any {
	t.Helper()
	out, ok := Filter(rel, []byte(in))
	if !ok {
		t.Fatalf("not json: %s", in)
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestFilter(t *testing.T) {
	// a sales page: amounts go, counts and quantities stay, the page total stays
	m := filter(t, "/sales", `{"items":[{"id":"s1","amount":1200,"paid":0,"delivered":40,"products":[{"unitPrice":30,"quantity":40}]}],
		"total":7,"page":1,"pageSize":25,"kpis":{"sales":7,"amount":9000,"drafts":1},"totals":{"subtotal":10,"total":10,"balance":4,"remaining":3}}`)
	it := m["items"].([]any)[0].(map[string]any)
	if it["amount"] != nil || it["paid"] != nil || it["delivered"] != float64(40) {
		t.Fatalf("item: %v", it)
	}
	if p := it["products"].([]any)[0].(map[string]any); p["unitPrice"] != nil || p["quantity"] != float64(40) {
		t.Fatalf("product: %v", p)
	}
	if m["total"] != float64(7) {
		t.Fatalf("page total removed: %v", m["total"])
	}
	tot := m["totals"].(map[string]any)
	if tot["total"] != nil || tot["balance"] != nil || tot["remaining"] != float64(3) {
		t.Fatalf("totals: %v", tot)
	}
	if k := m["kpis"].(map[string]any); k["amount"] != nil || k["sales"] != float64(7) {
		t.Fatalf("kpis: %v", k)
	}

	// stock: a balance next to no amount is a quantity
	m = filter(t, "/stock/lots", `{"items":[{"balance":120,"lots":[{"in":5}]}]}`)
	if m["items"].([]any)[0].(map[string]any)["balance"] != float64(120) {
		t.Fatal("stock balance removed")
	}

	// transfers: value is money there
	m = filter(t, "/transfers", `{"items":[{"value":5000,"lineCount":2}],"total":1,"page":1,"pageSize":25}`)
	if it := m["items"].([]any)[0].(map[string]any); it["value"] != nil || it["lineCount"] != float64(2) {
		t.Fatalf("transfer: %v", it)
	}

	// dashboard: money KPIs and widget columns disappear, text amounts are masked
	m = filter(t, "/dashboard", `{"kpis":[{"key":"produced","value":10,"unit":"int"},{"key":"revenue","value":9,"unit":"rwf"}],
		"widgets":[{"columns":[{"key":"number","unit":"text"},{"key":"amount","unit":"rwf"}],"rows":[{"cells":{"number":"S-1","amount":50}}],
		"metrics":[{"key":"revenue","value":1,"unit":"rwf"}]}],"note":"Order S-1 for 1,250,000 RWF"}`)
	if k := m["kpis"].([]any); len(k) != 1 {
		t.Fatalf("kpis: %v", k)
	}
	w := m["widgets"].([]any)[0].(map[string]any)
	if len(w["columns"].([]any)) != 1 || len(w["metrics"].([]any)) != 0 {
		t.Fatalf("widget: %v", w)
	}
	if cells := w["rows"].([]any)[0].(map[string]any)["cells"].(map[string]any); cells["amount"] != nil || cells["number"] != "S-1" {
		t.Fatalf("cells: %v", cells)
	}
	if m["note"] != "Order S-1 for —" {
		t.Fatalf("note: %v", m["note"])
	}
}

func TestBlocked(t *testing.T) {
	for _, p := range []string{"/sales/receivables", "/sales/pdf/order/x", "/payroll/pdf/period/1", "/sales/customers/c1/statement", "/workforce/workers/w1/payments"} {
		if !blocked(p) {
			t.Errorf("%s not blocked", p)
		}
	}
	for _, p := range []string{"/sales", "/sales/pdf/delivery-note/d1", "/workforce/workers/w1", "/transfers/pdf/t1", "/production/pdf/report/1"} {
		if blocked(p) {
			t.Errorf("%s blocked", p)
		}
	}
}

func TestFilterPositionalTable(t *testing.T) {
	m := filter(t, "/reports/data/site-performance", `{"kpis":[{"label":"Revenue","value":5,"unit":"rwf"},{"label":"Produced","value":9,"unit":"int"}],
		"sections":[{"columns":[{"key":"code","unit":"text"},{"key":"revenue","unit":"rwf"},{"key":"produced","unit":"int"}],
		"rows":[["BTN-1",500,90]],"totals":["Total",500,90]}]}`)
	s := m["sections"].([]any)[0].(map[string]any)
	if len(s["columns"].([]any)) != 2 || len(s["rows"].([]any)[0].([]any)) != 2 || s["rows"].([]any)[0].([]any)[1] != float64(90) {
		t.Fatalf("section: %v", s)
	}
	if tot := s["totals"].([]any); len(tot) != 2 || tot[1] != float64(90) {
		t.Fatalf("totals: %v", tot)
	}
	if len(m["kpis"].([]any)) != 1 {
		t.Fatalf("kpis: %v", m["kpis"])
	}
}
