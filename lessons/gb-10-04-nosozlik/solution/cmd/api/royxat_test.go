// GET /orders (GB-6.08) va GET /admin/orders — keyingi darslarda ham ishlashi kerak. GB-9.06: ikkalasi sahifa shaklida
// ({"items":[…],"next":…,"prev":…}); GET /orders sahifasi — vazifa (TASK.md). seed.sql: 41 — Dilnozaniki, 42 — Jasurniki.
package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

// page — sahifa javobi testlar uchun: faqat ID'lar va havolalar.
type pageJSON struct {
	Items []struct {
		ID        int64  `json:"id"`
		UserID    int64  `json:"user_id"`
		CreatedAt string `json:"created_at"`
	} `json:"items"`
	Next string `json:"next"`
	Prev string `json:"prev"`
}

func decodePage(t *testing.T, body string) (pageJSON, []int64) {
	t.Helper()
	var p pageJSON
	if err := json.Unmarshal([]byte(body), &p); err != nil || p.Items == nil {
		t.Fatalf("javob sahifa emas: %s\n  kutilgan {\"items\":[…],\"next\":…,\"prev\":…} (GB-9.06; items boʻsh boʻlsa ham [] — null emas). GET /orders: TASK.md, 2-qadam", body)
	}
	ids := make([]int64, len(p.Items))
	for i, it := range p.Items {
		ids[i] = it.ID
	}
	return p, ids
}

// TestMyOrders — GET /orders: faqat oʻz buyurtmalari (GB-6.08), endi sahifa shaklida (GB-9.06 vazifasi, TASK.md 2-qadam).
func TestMyOrders(t *testing.T) {
	h, _ := testAPI(t)
	malika := `{"email":"malika@bozor.test","password":"oʻrik-uzum-qovun-ariq-9"}`
	if rec := send(h, "POST", "/users", malika, ""); rec.Code != http.StatusCreated {
		t.Fatalf("POST /users (Malika): %d %s", rec.Code, rec.Body)
	}
	for _, c := range []struct {
		who, login string
		want       []int64
	}{
		{"Dilnoza", dilnozaLogin, []int64{41}},
		{"Jasur", jasurLogin, []int64{42}},
		{"Malika (buyurtmasiz)", malika, []int64{}},
	} {
		rec := send(h, "GET", "/orders", "", login(t, h, c.login).Value)
		if rec.Code != http.StatusOK {
			t.Errorf("%s GET /orders: %d %s, kutilgan 200", c.who, rec.Code, rec.Body)
			continue
		}
		p, ids := decodePage(t, rec.Body.String())
		if !slices.Equal(ids, c.want) || p.Next != "" || p.Prev != "" {
			t.Errorf("%s GET /orders: items %v next %q prev %q\n  kutilgan items %v, havolasiz (bitta sahifa) — TASK.md, 2-qadam",
				c.who, ids, p.Next, p.Prev, c.want)
		}
	}
	if rec := send(h, "GET", "/orders", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("cookie'siz GET /orders: %d, kutilgan 401 (requireUser)", rec.Code)
	}
}

// TestAdminOrders — GET /admin/orders: hamma buyurtmalar sahifa shaklida, yangisi birinchi; xaridor — 403.
// seed.sql'da 41 va 42 bitta INSERT'da: created_at bir xil, tartibni id hal qiladi (42, keyin 41).
func TestAdminOrders(t *testing.T) {
	h, _ := testAPI(t)
	rec := send(h, "GET", "/admin/orders", "", login(t, h, adminLogin).Value)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin GET /admin/orders: %d %s, kutilgan 200", rec.Code, rec.Body)
	}
	if _, ids := decodePage(t, rec.Body.String()); !slices.Equal(ids, []int64{42, 41}) {
		t.Errorf("admin GET /admin/orders: items %v, kutilgan [42 41] (created_at DESC, id DESC)", ids)
	}
	if rec := send(h, "GET", "/admin/orders", "", login(t, h, dilnozaLogin).Value); rec.Code != http.StatusForbidden {
		t.Errorf("Dilnoza GET /admin/orders: %d, kutilgan 403 (route admin mux'da)", rec.Code)
	}
}

// Jadvalda yangi route'larning qatorlari bormi (TASK.md, 3-qadam)? TestAccess ularni ishga tushiradi.
func TestAccessRulesCoverTask(t *testing.T) {
	need := []struct {
		who, method, path string
		want              int
	}{
		{"anonim", "GET", "/orders", 401},
		{"anonim", "GET", "/admin/orders", 401},
		{"xaridor", "GET", "/admin/orders", 403}, // Dilnoza yoki Jasur
	}
	for _, n := range need {
		found := false
		for _, r := range accessRules {
			buyer := r.who == "dilnoza" || r.who == "jasur"
			if (r.who == n.who || n.who == "xaridor" && buyer) && r.method == n.method && r.path == n.path && r.want == n.want {
				found = true
			}
		}
		if !found {
			t.Errorf("accessRules'da qator yoʻq: %s %s %s → %d (TASK.md, 3-qadam: himoya_test.go jadvali)", n.who, n.method, n.path, n.want)
		}
	}
}
