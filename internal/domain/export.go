package domain

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
)

// MarshalResult writes the jury result file: requests ordered by number,
// each with id, status and shortages, plus free_stock.
func MarshalResult(st State) ([]byte, error) {
	requests := append([]RequestView{}, st.Requests...)
	sort.SliceStable(requests, func(i, j int) bool {
		return lessExportID(requests[i].ID, requests[j].ID)
	})
	doc := resultFile{
		Requests:  make([]resultRequest, len(requests)),
		FreeStock: freeStock(st),
	}
	for i, req := range requests {
		doc.Requests[i] = resultRequest{
			ID:        req.ID,
			Status:    req.Status,
			Shortages: shortages(req),
		}
	}
	body, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(body, '\n'), nil
}

type resultFile struct {
	Requests  []resultRequest `json:"requests"`
	FreeStock orderedInts     `json:"free_stock"`
}

type resultRequest struct {
	ID        string      `json:"id"`
	Status    Status      `json:"status"`
	Shortages orderedInts `json:"shortages"`
}

type orderedInts struct {
	keys []string
	vals map[string]int
}

func (o orderedInts) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, key := range o.keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		encoded, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		buf.Write(encoded)
		buf.WriteByte(':')
		buf.WriteString(strconv.Itoa(o.vals[key]))
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func shortages(req RequestView) orderedInts {
	vals := map[string]int{}
	var keys []string
	seen := map[string]bool{}
	order := req.ItemOrder
	if len(order) == 0 {
		order = sortedKeys(req.Deficit)
	}
	for _, code := range order {
		qty := req.Deficit[code]
		if qty <= 0 || seen[code] {
			continue
		}
		seen[code] = true
		keys = append(keys, code)
		vals[code] = qty
	}
	if keys == nil {
		keys = []string{}
	}
	if vals == nil {
		vals = map[string]int{}
	}
	return orderedInts{keys: keys, vals: vals}
}

func freeStock(st State) orderedInts {
	vals := map[string]int{}
	var keys []string
	seen := map[string]bool{}
	order := st.StockOrder
	if len(order) == 0 {
		order = sortedKeysOfStock(st.Stock)
	}
	for _, code := range order {
		row, ok := st.Stock[code]
		if !ok || seen[code] {
			continue
		}
		seen[code] = true
		keys = append(keys, code)
		vals[code] = row.Free
	}
	for _, code := range sortedKeysOfStock(st.Stock) {
		if seen[code] {
			continue
		}
		keys = append(keys, code)
		vals[code] = st.Stock[code].Free
	}
	if keys == nil {
		keys = []string{}
	}
	return orderedInts{keys: keys, vals: vals}
}

func lessExportID(a, b string) bool {
	an, aok := trailingNumber(a)
	bn, bok := trailingNumber(b)
	if aok && bok && an != bn {
		return an < bn
	}
	if aok != bok {
		return aok
	}
	return a < b
}

func sortedKeys(values map[string]int) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedKeysOfStock(values map[string]StockView) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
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
