package domain

import (
	"os"
	"testing"
)

func TestDemoAllocationAndCancel(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	ds, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	snap := NewSnapshot(ds)
	view := snap.View()

	assertStatus(t, view, "R103", StatusReserved)
	assertStatus(t, view, "R101", StatusReserved)
	assertStatus(t, view, "R104", StatusReserved)
	assertStatus(t, view, "R102", StatusWaiting)
	assertDeficit(t, view, "R102", map[string]int{"CORD": 2, "ONT": 2})
	assertStock(t, view, "CORD", 6, 4, 2)
	assertStock(t, view, "ONT", 6, 4, 2)
	assertStock(t, view, "ADAPTER", 4, 3, 1)
	assertNonNegative(t, view)

	if view.Requests[0].ID != "R104" || view.Requests[3].ID != "R101" {
		t.Fatalf("export must keep input order, got %s ... %s", view.Requests[0].ID, view.Requests[3].ID)
	}

	cancelled, err := snap.Cancel("R101")
	if err != nil {
		t.Fatal(err)
	}
	after := cancelled.View()
	assertStatus(t, after, "R101", StatusCancelled)
	assertStatus(t, after, "R103", StatusReserved)
	assertStatus(t, after, "R104", StatusReserved)
	assertStatus(t, after, "R102", StatusReserved)
	assertDeficit(t, after, "R102", map[string]int{})
	assertStock(t, after, "CORD", 6, 6, 0)
	assertStock(t, after, "ONT", 6, 5, 1)
	assertStock(t, after, "ADAPTER", 4, 4, 0)
	assertNonNegative(t, after)

	if _, err := cancelled.Cancel("R101"); err != ErrNotReserved {
		t.Fatalf("second cancel: %v", err)
	}
	if _, err := cancelled.Cancel("R999"); err != ErrRequestNotFound {
		t.Fatalf("missing cancel: %v", err)
	}
}

func TestPriorityBeforeNumberAndNoPartial(t *testing.T) {
	ds := Dataset{
		Stock: map[string]int{"A": 5, "B": 5},
		Requests: []InputRequest{
			{ID: "R10", Priority: 1, Items: map[string]int{"A": 3}},
			{ID: "R2", Priority: 1, Items: map[string]int{"A": 3}},
			{ID: "R1", Priority: 2, Items: map[string]int{"A": 1, "B": 9}},
		},
	}
	view := NewSnapshot(ds).View()
	assertStatus(t, view, "R2", StatusReserved)
	assertStatus(t, view, "R10", StatusWaiting)
	assertDeficit(t, view, "R10", map[string]int{"A": 1})
	assertStatus(t, view, "R1", StatusWaiting)
	assertDeficit(t, view, "R1", map[string]int{"B": 4})
	assertStock(t, view, "A", 5, 3, 2)
	assertStock(t, view, "B", 5, 0, 5)
}

func TestInputOrderDoesNotChangeWinners(t *testing.T) {
	first := Dataset{
		Stock: map[string]int{"CORD": 2},
		Requests: []InputRequest{
			{ID: "R200", Priority: 2, Items: map[string]int{"CORD": 2}},
			{ID: "R100", Priority: 1, Items: map[string]int{"CORD": 2}},
		},
	}
	second := Dataset{
		Stock:    first.Stock,
		Requests: []InputRequest{first.Requests[1], first.Requests[0]},
	}
	a := NewSnapshot(first).View()
	b := NewSnapshot(second).View()
	assertStatus(t, a, "R100", StatusReserved)
	assertStatus(t, b, "R100", StatusReserved)
	assertStatus(t, a, "R200", StatusWaiting)
	assertStatus(t, b, "R200", StatusWaiting)
}

func TestUnknownCodeIsZeroStock(t *testing.T) {
	view := NewSnapshot(Dataset{
		Stock:    map[string]int{"CORD": 1},
		Requests: []InputRequest{{ID: "R1", Priority: 1, Items: map[string]int{"MODEM": 1}}},
	}).View()
	assertStatus(t, view, "R1", StatusWaiting)
	assertDeficit(t, view, "R1", map[string]int{"MODEM": 1})
	assertStock(t, view, "MODEM", 0, 0, 0)
	assertStock(t, view, "CORD", 1, 0, 1)
}

func requestByID(view State, id string) RequestView {
	for _, req := range view.Requests {
		if req.ID == id {
			return req
		}
	}
	return RequestView{}
}

func assertStatus(t *testing.T, view State, id string, status Status) {
	t.Helper()
	req := requestByID(view, id)
	if req.ID == "" {
		t.Fatalf("missing %s", id)
	}
	if req.Status != status {
		t.Fatalf("%s status %s, want %s", id, req.Status, status)
	}
}

func assertDeficit(t *testing.T, view State, id string, want map[string]int) {
	t.Helper()
	got := requestByID(view, id).Deficit
	if len(got) != len(want) {
		t.Fatalf("%s deficit %v, want %v", id, got, want)
	}
	for code, qty := range want {
		if got[code] != qty {
			t.Fatalf("%s deficit %v, want %v", id, got, want)
		}
	}
}

func assertStock(t *testing.T, view State, code string, total, reserved, free int) {
	t.Helper()
	got, ok := view.Stock[code]
	if !ok {
		t.Fatalf("missing stock %s", code)
	}
	if got.Total != total || got.Reserved != reserved || got.Free != free {
		t.Fatalf("%s stock %+v, want total %d reserved %d free %d", code, got, total, reserved, free)
	}
}

func assertNonNegative(t *testing.T, view State) {
	t.Helper()
	for code, row := range view.Stock {
		if row.Free < 0 || row.Reserved < 0 || row.Total < 0 {
			t.Fatalf("negative stock %s %+v", code, row)
		}
		if row.Reserved+row.Free != row.Total {
			t.Fatalf("stock invariant %s %+v", code, row)
		}
	}
}

//                  _\_.                  ._/_
//               .\'    ```-`\|    |/'-'''    `/.
//             .\'            \|  |/            `/.
//          \.\'               \||/               `/./
//         .'              ._._ || _._.              `.
//        ./             ./'  | || |  `\.             \.
//       /'            .'\ \  / /\ \  / /`.            `\
//      /|            /|  \ \/ /..\ \/ /  |\            |\
//      /|            /  /'   .\||/.   `\  \            |\
//       /|          /` .'.---.    .---.`. '\          |\
//        '/-/|--|-/'  / /     \  /     \ \  `\-|--|\-\`
//                    | /       \/       \ |
//                    | `.   ._()()_.   .' |
//                 _\_\|  `._\.    ./_.'  |/_/_
//             \_\`            \__/            '/_/
//           \`    ____     o   /\   o     ____    '/
//           =   .'`.   o    o /  \ o   o    .'`.   =
//           '/  |   `._____..'    `.._____.'   |  \`
//           -/        \                  /        \-
//            '/-       \       ..       /       -\`
//              '/     _.\      `'      /._     \`      PATRICK
//               '//-''   \     ||     /   ``-\\`
//                         \____/\____/
