package domain

import (
	"os"
	"reflect"
	"testing"
)

func TestWarehouseAllocationAndCancellation(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/warehouses_demo.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSnapshot(data)
	before := s.View()
	want := []Source{{"Север", "ONT", 2}, {"Центр", "ONT", 3}, {"Запад", "ONT", 1}}
	if !reflect.DeepEqual(before.Requests[1].Sources, want) ||
		len(before.Requests[0].Sources) != 0 || before.Requests[0].Deficit["ADAPTER"] != 1 ||
		before.Requests[2].Deficit["ONT"] != 3 {
		t.Fatalf("before: %+v", before)
	}
	next, err := s.Cancel("R101")
	if err != nil {
		t.Fatal(err)
	}
	after := next.View()
	want = []Source{{"Запад", "ONT", 1}, {"Центр", "ONT", 2}}
	if !reflect.DeepEqual(after.Requests[2].Sources, want) || after.Requests[2].Status != StatusReserved ||
		len(after.Requests[1].Sources) != 0 || after.Warehouses["Север"]["ONT"].Free != 2 ||
		after.Warehouses["Центр"]["ONT"].Free != 1 || after.Stock["ONT"].Free != 3 {
		t.Fatalf("after: %+v", after)
	}
	if !reflect.DeepEqual(before, s.View()) {
		t.Fatal("cancel mutated original snapshot")
	}
}

func TestWarehouseDonorTieAndExistingReserve(t *testing.T) {
	data, err := Parse([]byte(`{"warehouses":[{"id":"Z","stock":{"M":4}},{"id":"A","stock":{"M":4}},{"id":"B","stock":{}}],"requests":[{"id":"R1","priority":1,"warehouse":"B","items":{"M":2}},{"id":"R2","priority":2,"warehouse":"B","items":{"M":3}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	s := NewSnapshot(data)
	if s.Requests[0].Sources[0].Warehouse != "A" || s.Requests[1].Sources[0].Warehouse != "Z" {
		t.Fatal(s.Requests)
	}
	next, err := s.Cancel("R1")
	if err != nil || !reflect.DeepEqual(next.Requests[1], s.Requests[1]) {
		t.Fatal(next.Requests, err)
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
