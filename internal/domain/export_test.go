package domain

import (
	"bytes"
	"os"
	"testing"
)

func TestMarshalResultMatchesEtalons(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	ds, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	snap := NewSnapshot(ds)
	before, err := MarshalResult(snap.View())
	if err != nil {
		t.Fatal(err)
	}
	wantBefore, err := os.ReadFile("../../testdata/expected_before_cancel.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, wantBefore) {
		t.Fatalf("before:\n%s\nwant:\n%s", before, wantBefore)
	}

	afterSnap, err := snap.Cancel("R101")
	if err != nil {
		t.Fatal(err)
	}
	after, err := MarshalResult(afterSnap.View())
	if err != nil {
		t.Fatal(err)
	}
	wantAfter, err := os.ReadFile("../../testdata/expected_after_cancel_R101.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, wantAfter) {
		t.Fatalf("after:\n%s\nwant:\n%s", after, wantAfter)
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
