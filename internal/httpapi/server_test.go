package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"rtk-hack-in-home/internal/session"
)

func TestAPIDemoFlow(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	web := t.TempDir()
	if err := os.WriteFile(filepath.Join(web, "index.html"), []byte("ui"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(session.New(), web))
	t.Cleanup(srv.Close)

	empty := getJSON(t, srv.URL+"/api/state")
	if empty["loaded"] != false {
		t.Fatalf("state before import: %v", empty["loaded"])
	}

	denied := post(t, srv.URL+"/api/export", nil)
	if denied.StatusCode != http.StatusNotFound {
		t.Fatalf("export before import: %d", denied.StatusCode)
	}
	denied.Body.Close()

	res := post(t, srv.URL+"/api/import", raw)
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("import %d %s", res.StatusCode, body)
	}
	res.Body.Close()

	bad := post(t, srv.URL+"/api/import", []byte("{"))
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad import %d", bad.StatusCode)
	}
	var errBody errorBody
	if err := json.NewDecoder(bad.Body).Decode(&errBody); err != nil {
		t.Fatal(err)
	}
	bad.Body.Close()
	if errBody.Error == "" {
		t.Fatal("missing error reason")
	}

	state := getJSON(t, srv.URL+"/api/state")
	if state["loaded"] != true {
		t.Fatal("good dataset was replaced")
	}

	exported := get(t, srv.URL+"/api/export")
	if exported.StatusCode != http.StatusOK {
		t.Fatalf("export %d", exported.StatusCode)
	}
	if exported.Header.Get("Content-Disposition") != `attachment; filename="result.json"` {
		t.Fatalf("disposition %q", exported.Header.Get("Content-Disposition"))
	}
	var doc struct {
		Requests []struct {
			ID        string         `json:"id"`
			Status    string         `json:"status"`
			Shortages map[string]int `json:"shortages"`
		} `json:"requests"`
		FreeStock map[string]int `json:"free_stock"`
	}
	if err := json.NewDecoder(exported.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	exported.Body.Close()
	if doc.Requests[0].ID != "R101" || doc.Requests[1].Shortages["CORD"] != 2 || doc.FreeStock["ADAPTER"] != 1 {
		t.Fatalf("export %+v free %+v", doc.Requests, doc.FreeStock)
	}

	cancelled := post(t, srv.URL+"/api/requests/R101/cancel", nil)
	if cancelled.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(cancelled.Body)
		t.Fatalf("cancel %d %s", cancelled.StatusCode, body)
	}
	cancelled.Body.Close()

	again := post(t, srv.URL+"/api/requests/R101/cancel", nil)
	if again.StatusCode != http.StatusConflict {
		t.Fatalf("second cancel %d", again.StatusCode)
	}
	again.Body.Close()

	page := get(t, srv.URL+"/")
	body, _ := io.ReadAll(page.Body)
	page.Body.Close()
	if page.StatusCode != http.StatusOK || string(body) != "ui" {
		t.Fatalf("static %d %q", page.StatusCode, body)
	}

	hidden := get(t, srv.URL+"/go.mod")
	hidden.Body.Close()
	if hidden.StatusCode != http.StatusNotFound {
		t.Fatalf("go.mod %d", hidden.StatusCode)
	}
}

func TestCancelUnknown(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	store := session.New()
	if _, err := store.Import(t.Context(), raw); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(store, t.TempDir()))
	t.Cleanup(srv.Close)
	res := post(t, srv.URL+"/api/requests/missing/cancel", nil)
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("%d", res.StatusCode)
	}
}

func post(t *testing.T, url string, body []byte) *http.Response {
	t.Helper()
	res, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func get(t *testing.T, url string) *http.Response {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func getJSON(t *testing.T, url string) map[string]any {
	t.Helper()
	res := get(t, url)
	defer res.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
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
