package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"strings"

	"rtk-hack-in-home/internal/domain"
	"rtk-hack-in-home/internal/session"
)

const maxImportBytes = 1 << 20

type errorBody struct {
	Error string `json:"error"`
}

type stateBody struct {
	Warehouses map[string]map[string]domain.StockView `json:"warehouses,omitempty"`
	Loaded     bool                                   `json:"loaded"`
	Requests   []domain.RequestView                   `json:"requests"`
	Stock      map[string]domain.StockView            `json:"stock"`
}

// New routes the dispatcher API and the frontend files.
func New(svc Service, webRoot string) http.Handler {
	mux := http.NewServeMux()
	h := &handler{svc: svc}
	mux.HandleFunc("POST /api/import", h.importDataset)
	mux.HandleFunc("GET /api/state", h.state)
	mux.HandleFunc("POST /api/requests/{id}/cancel", h.cancel)
	mux.HandleFunc("POST /api/clear", h.clear)
	mux.HandleFunc("GET /api/history", h.history)
	mux.HandleFunc("GET /api/export", h.exportDataset)
	mux.Handle("/", staticFiles(webRoot))
	return mux
}

type handler struct {
	svc Service
}

func (h *handler) importDataset(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "Файл слишком большой")
			return
		}
		writeError(w, http.StatusBadRequest, "Не удалось прочитать файл")
		return
	}
	st, err := h.svc.Import(r.Context(), raw)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stateBody{Loaded: true, Requests: st.Requests, Stock: st.Stock, Warehouses: st.Warehouses})
}

func (h *handler) state(w http.ResponseWriter, r *http.Request) {
	st, loaded, err := h.svc.State(r.Context())
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stateBody{Loaded: loaded, Requests: st.Requests, Stock: st.Stock, Warehouses: st.Warehouses})
}

func (h *handler) cancel(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.Cancel(r.Context(), r.PathValue("id"))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stateBody{Loaded: true, Requests: st.Requests, Stock: st.Stock, Warehouses: st.Warehouses})
}

func (h *handler) clear(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Clear(r.Context()); err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stateBody{
		Loaded:   false,
		Requests: []domain.RequestView{},
		Stock:    map[string]domain.StockView{},
	})
}

func (h *handler) history(w http.ResponseWriter, r *http.Request) {
	operations, err := h.svc.History(r.Context())
	if err != nil {
		writeAPIError(w, err)
		return
	}
	if operations == nil {
		operations = []session.Operation{}
	}
	writeJSON(w, http.StatusOK, struct {
		Operations []session.Operation `json:"operations"`
	}{Operations: operations})
}

func (h *handler) exportDataset(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.Export(r.Context())
	if err != nil {
		writeAPIError(w, err)
		return
	}
	payload, err := domain.MarshalResult(st)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="result.json"`)
	_, _ = w.Write(payload)
}

func writeAPIError(w http.ResponseWriter, err error) {
	var validation *domain.ValidationError
	switch {
	case errors.As(err, &validation):
		writeError(w, http.StatusBadRequest, validation.Reason)
	case errors.Is(err, session.ErrNoDataset), errors.Is(err, domain.ErrRequestNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrNotReserved):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка")
	}
}

func writeError(w http.ResponseWriter, code int, reason string) {
	writeJSON(w, code, errorBody{Error: reason})
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(body)
}

func staticFiles(root string) http.Handler {
	files := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if blockedStatic(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
}

func blockedStatic(urlPath string) bool {
	p := path.Clean("/" + urlPath)
	switch {
	case p == "/go.mod" || p == "/go.sum":
		return true
	case p == "/.git" || strings.HasPrefix(p, "/.git/"):
		return true
	case p == "/cmd" || strings.HasPrefix(p, "/cmd/"):
		return true
	case p == "/internal" || strings.HasPrefix(p, "/internal/"):
		return true
	case strings.HasSuffix(p, ".go"):
		return true
	default:
		return false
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
