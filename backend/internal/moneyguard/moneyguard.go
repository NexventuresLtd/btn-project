// Package moneyguard keeps money away from the roles that must never see it (owner decision): Supervisors, Lead
// Operators, Operators and the Stock Officer work with quantities only. For a user without "money.view":
//
//   - the money-only endpoints (receivables, statements, delivery pricing, spend reports, commercial documents,
//     wage sheets, money PDFs) answer 403;
//   - every JSON response is filtered before it leaves the API: amounts are set to null, money KPIs / metrics /
//     table columns (unit "rwf") are removed, and amounts written in text ("1,250 RWF") become "—".
//
// The filter runs inside the export middleware, so CSV / XLSX / JSON exports are filtered too; PDFs strip
// amounts at drawing time (pdf.Options.HideMoney).
package moneyguard

import (
	"bytes"
	"encoding/json"
	"strings"

	"btn-ops/internal/auth"
	"btn-ops/internal/httpx"
	"btn-ops/internal/pdf"

	"github.com/gofiber/fiber/v2"
)

// Permission is the permission that lets a user see amounts.
const Permission auth.Permission = "money.view"

// Blocked are path prefixes (after /api, without the /v1 alias) that only carry money.
var Blocked = []string{
	"/sales/receivables",
	"/sales/delivery-charges",
	"/sales/approvals",
	"/sales/pdf/report",
	"/sales/pdf/orders-report",
	"/sales/pdf/order/",
	"/sales/pdf/quotation/",
	"/sales/pdf/confirmation/",
	"/sales/pdf/statement/",
	"/sales/pdf/receivables",
	"/procurement/reports/spend",
	"/reports/pdf/orders-summary",
	"/reports/data/orders-summary",
	"/reports/pdf/procurement-expense",
	"/reports/data/procurement-expense",
	"/procurement/pdf/",
	"/payroll/pdf/",
	"/workforce/workers/", // payment history (…/payments, …/payments/pdf) — checked with paymentsPath
}

// blocked reports whether rel (path after /api) is money-only.
func blocked(rel string) bool {
	for _, p := range Blocked {
		if p == "/workforce/workers/" {
			if strings.HasPrefix(rel, p) && strings.Contains(rel, "/payments") {
				return true
			}
			continue
		}
		if strings.HasPrefix(rel, p) {
			return true
		}
	}
	// customer statements (/sales/customers/:id/statement)
	return strings.HasPrefix(rel, "/sales/customers/") && strings.HasSuffix(rel, "/statement")
}

// moneyKeys always hold an amount.
var moneyKeys = set(
	"amount", "adjustmentAmount", "basicAmount", "calculatedGross", "charge", "collected", "credit", "debit",
	"defaultPrice", "deliveryCharge", "depositAmount", "discountAmount", "dailyWage", "dailyRate", "halfDayRate",
	"overtimeRate", "estimatedTotal", "estimatedUnitCost", "totalValue", "unitPrice", "unitCost", "unitValue",
	"receivedValue", "orderedValue", "grossProfit", "materialCost", "prevProfit", "profit", "revenue", "receivables",
	"spendMonth", "spendYear", "totalSales", "withBalance", "subtotal", "grossAmount", "netAmount", "foodDeduction",
	"otherDeduction", "overtimeAmount", "pieceAmount", "minPrice", "minAmount", "maxAmount", "wages", "invoiced",
	"d0_30", "d31_60", "d61_90", "d90p", "paid", "lineTotal", "price", "cost", "totalCost", "gross", "net",
	"deductions", "labourCost", "costPerBlock", "pettyCashApprovalLimit", "imprestAmount", "gainValue", "lossValue",
	"absValue", "valueGain", "valueLoss", "stockValue", "totalAmount", "balanceDue", "outstandingAmount", "food",
	"expenses", "pettyCash", "materials", "spend", "budget", "income",
)

// ambiguousKeys hold an amount only next to another amount (a totals block, a payroll calculation, a statement row)
// or in the modules where they are always money (see moneyPrefixes); elsewhere they are counts or quantities.
var ambiguousKeys = set("total", "value", "balance", "other", "basic", "overtime", "piece", "adjustment", "discount",
	"outstanding", "opening", "closing", "returned", "ordered", "received")

// moneyPrefixes: modules where "value" / "total" are always amounts.
var moneyPrefixes = map[string]map[string]bool{
	"/transfers":   set("value"),
	"/materials":   set("value"),
	"/procurement": set("value", "total"),
	"/stockcount":  set("value"),
}

// textKeys may carry an amount written in a sentence (notifications, hints).
var textKeys = set("text", "body", "message", "hint", "summary", "description", "title", "label")

// Middleware applies the rules above to signed-in users without money.view. Register it inside the export
// middleware so exports are filtered as well.
func Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		u := auth.FromCtx(c)
		if u == nil || u.Can(Permission) {
			return c.Next()
		}
		rel := strings.TrimPrefix(c.Path(), "/api")
		if blocked(rel) {
			return httpx.Forbidden("error.money_hidden")
		}
		if err := c.Next(); err != nil {
			return err
		}
		if !strings.Contains(string(c.Response().Header.ContentType()), "json") {
			return nil
		}
		body := c.Response().Body()
		if len(body) == 0 {
			return nil
		}
		out, ok := Filter(rel, body)
		if ok && !bytes.Equal(out, body) {
			c.Response().SetBodyRaw(out)
			c.Response().Header.Del(fiber.HeaderETag)
			c.Response().Header.Del(fiber.HeaderContentLength)
		}
		return nil
	}
}

// Filter removes money from a JSON document served at rel; ok=false when body is not JSON.
func Filter(rel string, body []byte) ([]byte, bool) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, false
	}
	extra := map[string]bool{}
	for p, keys := range moneyPrefixes {
		if strings.HasPrefix(rel, p) {
			extra = keys
		}
	}
	before, err := encode(doc)
	if err != nil {
		return nil, false
	}
	after, err := encode(walk(doc, extra))
	if err != nil {
		return nil, false
	}
	if bytes.Equal(before, after) {
		return body, true // nothing to remove: keep the response (and its ETag) as it was
	}
	return after, true
}

func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func walk(v any, extra map[string]bool) any {
	switch x := v.(type) {
	case map[string]any:
		return walkObject(x, extra)
	case []any:
		out := make([]any, 0, len(x))
		for _, e := range x {
			if isMoneyUnit(e) {
				continue // a money KPI / metric / column / bar
			}
			out = append(out, walk(e, extra))
		}
		return out
	case string:
		return pdf.HideMoney(x)
	}
	return v
}

func walkObject(m map[string]any, extra map[string]bool) map[string]any {
	_, paged := m["pageSize"] // a page envelope: its "total" is the number of rows
	hasMoney := false
	for k, v := range m {
		if moneyKeys[k] && isNumber(v) {
			hasMoney = true
			break
		}
	}
	// a widget / report table: drop the money columns' cells too (cells by key, or positional rows and totals)
	if cols, ok := m["columns"].([]any); ok {
		var drop []string
		dropIdx := map[int]bool{}
		for i, c := range cols {
			if isMoneyUnit(c) {
				dropIdx[i] = true
			}
		}
		if len(dropIdx) > 0 {
			cut := func(a []any) []any {
				if len(a) != len(cols) {
					return a
				}
				out := make([]any, 0, len(a))
				for i, v := range a {
					if !dropIdx[i] {
						out = append(out, v)
					}
				}
				return out
			}
			if rows, ok := m["rows"].([]any); ok {
				for i, r := range rows {
					if ra, ok := r.([]any); ok {
						rows[i] = cut(ra)
					}
				}
			}
			if tot, ok := m["totals"].([]any); ok {
				m["totals"] = cut(tot)
			}
		}
		for _, c := range cols {
			if isMoneyUnit(c) {
				if cm, ok := c.(map[string]any); ok {
					if k, ok := cm["key"].(string); ok {
						drop = append(drop, k)
					}
				}
			}
		}
		if rows, ok := m["rows"].([]any); ok && len(drop) > 0 {
			for _, r := range rows {
				if rm, ok := r.(map[string]any); ok {
					if cells, ok := rm["cells"].(map[string]any); ok {
						for _, k := range drop {
							delete(cells, k)
						}
					}
				}
			}
		}
	}
	for k, v := range m {
		switch {
		case moneyKeys[k] && isMoneyValue(v):
			m[k] = nil
		case ambiguousKeys[k] && isNumber(v) && !(paged && k == "total") && (hasMoney || extra[k]):
			m[k] = nil
		case textKeys[k]:
			if s, ok := v.(string); ok {
				m[k] = pdf.HideMoney(s)
				continue
			}
			m[k] = walk(v, extra)
		default:
			m[k] = walk(v, extra)
		}
	}
	return m
}

// isMoneyUnit: an object whose unit / format says RWF (dashboard KPIs, widget metrics, columns, bars).
func isMoneyUnit(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for _, k := range []string{"unit", "format", "type"} {
		if s, ok := m[k].(string); ok && (strings.EqualFold(s, "rwf") || strings.EqualFold(s, "money")) {
			return true
		}
	}
	return false
}

func isNumber(v any) bool {
	switch v.(type) {
	case json.Number, float64, int, int64:
		return true
	}
	return false
}

// isMoneyValue: a number, or a nested object of numbers (e.g. {"revenue": {"value": 1}} or a totals map).
func isMoneyValue(v any) bool {
	if isNumber(v) {
		return true
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s) != "" && strings.Trim(s, "0123456789.,- ") == ""
	}
	return false
}

func set(keys ...string) map[string]bool {
	m := make(map[string]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}
