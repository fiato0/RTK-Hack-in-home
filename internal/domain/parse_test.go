package domain

import (
	"strings"
	"testing"
)

func TestParseRejectsBrokenFiles(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "   ", want: "Файл пуст"},
		{name: "array", raw: "[]", want: "Ожидается JSON-объект с полями stock и requests"},
		{name: "syntax", raw: "{", want: "Файл не является корректным JSON"},
		{name: "two values", raw: `{"stock":{},"requests":[]}{}`, want: "несколько JSON-значений"},
		{name: "no stock", raw: `{"requests":[]}`, want: "нет объекта stock"},
		{name: "negative", raw: `{"stock":{"CORD":-1},"requests":[]}`, want: "не может быть отрицательным"},
		{name: "float", raw: `{"stock":{"CORD":1.5},"requests":[]}`, want: "целым числом"},
		{name: "duplicate", raw: `{"stock":{"A":1},"requests":[{"id":"R1","priority":1,"items":{"A":1}},{"id":"R1","priority":1,"items":{"A":1}}]}`, want: "Повторяющийся идентификатор"},
		{name: "empty items", raw: `{"stock":{"A":1},"requests":[{"id":"R1","priority":1,"items":{}}]}`, want: "не указан состав"},
		{name: "partial status", raw: `{"stock":{"A":2},"requests":[{"id":"R1","priority":1,"status":"waiting","items":{"A":1}},{"id":"R2","priority":1,"items":{"A":1}}]}`, want: "у каждой заявки или ни у одной"},
		{name: "priority", raw: `{"stock":{},"requests":[{"id":"R1","priority":0,"items":{}}]}`, want: "больше нуля"},
		{name: "qty", raw: `{"stock":{"CORD":1},"requests":[{"id":"R1","priority":1,"items":{"CORD":0}}]}`, want: "больше нуля"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.raw))
			if err == nil {
				t.Fatal("expected error")
			}
			ve, ok := err.(*ValidationError)
			if !ok {
				t.Fatalf("got %T %v", err, err)
			}
			if !strings.Contains(ve.Reason, tc.want) {
				t.Fatalf("reason %q, want substring %q", ve.Reason, tc.want)
			}
		})
	}
}

func TestParseAcceptsExportedStockObject(t *testing.T) {
	raw := []byte(`{"stock":{"CORD":{"total":2,"reserved":2,"free":0}},"requests":[{"id":"R1","priority":1,"items":{"CORD":2}}]}`)
	ds, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if ds.Restore || ds.Stock["CORD"] != 2 {
		t.Fatalf("%+v", ds)
	}
	view := NewSnapshot(ds).View()
	assertStatus(t, view, "R1", StatusReserved)
}

func TestParseRestoresExportedStatuses(t *testing.T) {
	raw := []byte(`{"stock":{"CORD":2},"free":{"CORD":2},"requests":[{"id":"R1","priority":1,"status":"cancelled","items":{"CORD":2},"deficit":{}}]}`)
	ds, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !ds.Restore {
		t.Fatal("expected restore")
	}
	view := NewSnapshot(ds).View()
	assertStatus(t, view, "R1", StatusCancelled)
	assertStock(t, view, "CORD", 2, 0, 2)
}

func TestParseAllowsLeadingBOM(t *testing.T) {
	raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"stock":{"A":1},"requests":[]}`)...)
	ds, err := Parse(raw)
	if err != nil || ds.Stock["A"] != 1 {
		t.Fatal(err, ds.Stock)
	}
}

func TestParseAcceptsEmptyRequestList(t *testing.T) {
	ds, err := Parse([]byte(`{"stock":{"CORD":2},"requests":[],"note":"ignored"}`))
	if err != nil {
		t.Fatal(err)
	}
	if ds.Stock["CORD"] != 2 || len(ds.Requests) != 0 {
		t.Fatalf("%+v", ds)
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
