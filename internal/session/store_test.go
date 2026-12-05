package session

import (
	"context"
	"os"
	"testing"

	"rtk-hack-in-home/internal/domain"
)

func TestFailedImportKeepsPreviousDataset(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	store := New()
	ctx := context.Background()
	if _, err := store.Import(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Import(ctx, []byte("{")); err == nil {
		t.Fatal("expected validation error")
	}
	st, loaded, err := store.State(ctx)
	if err != nil || !loaded {
		t.Fatalf("loaded %v err %v", loaded, err)
	}
	if st.Stock["ONT"].Free != 2 {
		t.Fatalf("stock changed after bad import: %+v", st.Stock["ONT"])
	}

	if _, err := store.Export(ctx); err != nil {
		t.Fatal(err)
	}
	after, err := store.Cancel(ctx, "R101")
	if err != nil {
		t.Fatal(err)
	}
	if after.Stock["ONT"].Free != 1 {
		t.Fatalf("after cancel ONT free %d", after.Stock["ONT"].Free)
	}
	if _, err := store.Cancel(ctx, "R101"); err != domain.ErrNotReserved {
		t.Fatalf("second cancel: %v", err)
	}
	kept, _, _ := store.State(ctx)
	if kept.Stock["ONT"].Free != 1 {
		t.Fatalf("second cancel changed stock: %+v", kept.Stock["ONT"])
	}
}

func TestHistoryRecordsImportCancelAndClear(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	store := New()
	ctx := context.Background()
	if _, err := store.Import(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Cancel(ctx, "R101"); err != nil {
		t.Fatal(err)
	}
	if err := store.Clear(ctx); err != nil {
		t.Fatal(err)
	}
	if _, loaded, err := store.State(ctx); err != nil || loaded {
		t.Fatalf("loaded %v err %v", loaded, err)
	}
	if _, err := store.Export(ctx); err != ErrNoDataset {
		t.Fatalf("export after clear: %v", err)
	}
	ops, err := store.History(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 3 || ops[0].Kind != "clear" || ops[1].Kind != "cancel" || ops[2].Kind != "import" {
		t.Fatalf("%+v", ops)
	}
	if ops[1].RequestID != "R101" || !contains(ops[1].Result, "R102") {
		t.Fatalf("cancel result: %+v", ops[1])
	}
	if err := store.Clear(ctx); err != ErrNoDataset {
		t.Fatalf("second clear: %v", err)
	}
}

func contains(s, part string) bool {
	return len(s) >= len(part) && (s == part || len(part) == 0 || indexOf(s, part) >= 0)
}

func indexOf(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}

func TestExportBeforeImport(t *testing.T) {
	_, err := New().Export(context.Background())
	if err != ErrNoDataset {
		t.Fatalf("%v", err)
	}
	st, loaded, err := New().State(context.Background())
	if err != nil || loaded || len(st.Requests) != 0 {
		t.Fatalf("loaded %v err %v requests %d", loaded, err, len(st.Requests))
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
