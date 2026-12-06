package domain

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
)

func parseWarehouses(raw json.RawMessage) (WarehouseStock, map[string]int, []string, error) {
	var rows []struct {
		ID    string
		Stock json.RawMessage
	}
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) == 0 {
		return nil, nil, nil, &ValidationError{Reason: "warehouses должен быть непустым массивом складов"}
	}
	stocks := WarehouseStock{}
	total := map[string]int{}
	for _, row := range rows {
		if strings.TrimSpace(row.ID) == "" || stocks[row.ID] != nil {
			return nil, nil, nil, &ValidationError{Reason: "Для каждого склада нужен уникальный непустой id"}
		}
		stock, _, err := parseStock(row.Stock)
		if err != nil {
			return nil, nil, nil, err
		}
		stocks[row.ID] = stock
		for code, qty := range stock {
			if qty > math.MaxInt-total[code] {
				return nil, nil, nil, &ValidationError{Reason: "Суммарный остаток слишком велик: " + code}
			}
			total[code] += qty
		}
	}
	return stocks, total, slices.Sorted(maps.Keys(total)), nil
}

func copyWarehouses(in WarehouseStock) WarehouseStock {
	if in == nil {
		return nil
	}
	out := make(WarehouseStock, len(in))
	for id, stock := range in {
		out[id] = cloneMap(stock)
	}
	return out
}

func (s Snapshot) warehouseFree() WarehouseStock {
	free := copyWarehouses(s.Warehouses)
	for _, req := range s.Requests {
		for _, source := range req.Sources {
			free[source.Warehouse][source.Material] -= source.Quantity
		}
	}
	return free
}

// Called only after the combined free stock covers the entire request.
func allocateSources(free WarehouseStock, req Request) []Source {
	var sources []Source
	for _, code := range req.ItemOrder {
		donors := slices.Sorted(maps.Keys(free))
		sort.SliceStable(donors, func(i, j int) bool {
			a, b := donors[i], donors[j]
			if a == req.Warehouse || b == req.Warehouse {
				return a == req.Warehouse && b != req.Warehouse
			}
			return free[a][code] > free[b][code]
		})
		left := req.Items[code]
		for _, id := range donors {
			qty := min(left, free[id][code])
			if qty == 0 {
				continue
			}
			sources = append(sources, Source{Warehouse: id, Material: code, Quantity: qty})
			free[id][code] -= qty
			left -= qty
			if left == 0 {
				break
			}
		}
	}
	return sources
}

func (s Snapshot) warehouseView() map[string]map[string]StockView {
	if s.Warehouses == nil {
		return nil
	}
	free := s.warehouseFree()
	view := make(map[string]map[string]StockView, len(free))
	for id, stock := range s.Warehouses {
		view[id] = make(map[string]StockView, len(stock))
		for code, total := range stock {
			left := free[id][code]
			view[id][code] = StockView{Total: total, Reserved: total - left, Free: left}
		}
	}
	return view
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
