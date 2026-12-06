package domain

import (
	"errors"
	"sort"
	"strconv"
)

var (
	// ErrRequestNotFound means the id is not in the loaded dataset.
	ErrRequestNotFound = errors.New("заявка не найдена")
	// ErrNotReserved means cancel was asked for a request without an active reserve.
	ErrNotReserved = errors.New("отменить можно только действующий резерв")
)

// NewSnapshot reserves whole requests in priority order.
// Priority 1 runs before 2 and 3. Equal priority is ordered by the trailing
// number in the id (R2 before R10), then by the id string.
// A request is reserved only when every line fits into the free stock.
func NewSnapshot(in Dataset) Snapshot {
	snap := Snapshot{
		Warehouses: copyWarehouses(in.Warehouses),
		Initial:    cloneMap(in.Stock),
		StockOrder: append([]string{}, in.StockOrder...),
		Requests:   make([]Request, len(in.Requests)),
	}
	if snap.Initial == nil {
		snap.Initial = map[string]int{}
	}
	for i, req := range in.Requests {
		status := StatusWaiting
		if in.Restore {
			status = req.Status
		}
		snap.Requests[i] = Request{
			Warehouse: req.Warehouse,
			ID:        req.ID,
			Priority:  req.Priority,
			Items:     cloneMap(req.Items),
			ItemOrder: append([]string{}, req.ItemOrder...),
			Status:    status,
			Deficit:   map[string]int{},
		}
		for _, code := range req.ItemOrder {
			if _, ok := snap.Initial[code]; !ok {
				snap.Initial[code] = 0
				snap.StockOrder = append(snap.StockOrder, code)
			}
		}
		for code := range req.Items {
			if _, ok := snap.Initial[code]; !ok {
				snap.Initial[code] = 0
				snap.StockOrder = append(snap.StockOrder, code)
			}
		}
	}
	if in.Restore {
		snap.applyDeficits(snap.free())
		return snap
	}
	snap.redistribute()
	return snap
}

// Cancel releases one active reserve and redistributes freed stock
// among requests that are still waiting. Other reserves stay as they are.
func (s Snapshot) Cancel(id string) (Snapshot, error) {
	next := s.clone()
	idx := -1
	for i := range next.Requests {
		if next.Requests[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Snapshot{}, ErrRequestNotFound
	}
	if next.Requests[idx].Status != StatusReserved {
		return Snapshot{}, ErrNotReserved
	}
	next.Requests[idx].Sources = nil
	next.Requests[idx].Status = StatusCancelled
	next.Requests[idx].Deficit = map[string]int{}
	next.redistribute()
	return next, nil
}

// View builds the read model. Free stock is initial minus active reserves.
func (s Snapshot) View() State {
	reserved := map[string]int{}
	for _, req := range s.Requests {
		if req.Status != StatusReserved {
			continue
		}
		for code, qty := range req.Items {
			reserved[code] += qty
		}
	}

	stock := make(map[string]StockView, len(s.Initial))
	for code, total := range s.Initial {
		held := reserved[code]
		stock[code] = StockView{Total: total, Reserved: held, Free: total - held}
	}

	requests := make([]RequestView, len(s.Requests))
	for i, req := range s.Requests {
		requests[i] = RequestView{
			Sources:   append([]Source(nil), req.Sources...),
			Warehouse: req.Warehouse,
			ID:        req.ID,
			Priority:  req.Priority,
			Status:    req.Status,
			Items:     cloneMap(req.Items),
			ItemOrder: append([]string{}, req.ItemOrder...),
			Deficit:   cloneMap(req.Deficit),
		}
	}
	return State{Warehouses: s.warehouseView(), Requests: requests, Stock: stock, StockOrder: append([]string{}, s.StockOrder...)}
}

func (s *Snapshot) redistribute() {
	free := s.free()
	byWarehouse := s.warehouseFree()
	idxs := waitingIndexes(s.Requests)
	sort.SliceStable(idxs, func(a, b int) bool {
		return lessRequest(s.Requests[idxs[a]], idxs[a], s.Requests[idxs[b]], idxs[b])
	})
	for _, i := range idxs {
		if fits(free, s.Requests[i].Items) {
			if byWarehouse != nil {
				s.Requests[i].Sources = allocateSources(byWarehouse, s.Requests[i])
			}
			for code, qty := range s.Requests[i].Items {
				free[code] -= qty
			}
			s.Requests[i].Status = StatusReserved
		} else {
			s.Requests[i].Status = StatusWaiting
		}
	}
	s.applyDeficits(free)
}

func (s Snapshot) free() map[string]int {
	free := cloneMap(s.Initial)
	for _, req := range s.Requests {
		if req.Status != StatusReserved {
			continue
		}
		for code, qty := range req.Items {
			free[code] -= qty
		}
	}
	return free
}

func (s *Snapshot) applyDeficits(free map[string]int) {
	for i := range s.Requests {
		deficit := map[string]int{}
		if s.Requests[i].Status == StatusWaiting {
			for code, need := range s.Requests[i].Items {
				if have := free[code]; need > have {
					deficit[code] = need - have
				}
			}
		}
		s.Requests[i].Deficit = deficit
	}
}

func waitingIndexes(reqs []Request) []int {
	out := make([]int, 0, len(reqs))
	for i := range reqs {
		if reqs[i].Status == StatusWaiting {
			out = append(out, i)
		}
	}
	return out
}

func fits(free map[string]int, items map[string]int) bool {
	for code, qty := range items {
		if free[code] < qty {
			return false
		}
	}
	return true
}

func lessRequest(a Request, ia int, b Request, ib int) bool {
	if a.Priority != b.Priority {
		return a.Priority < b.Priority
	}
	an, aok := trailingNumber(a.ID)
	bn, bok := trailingNumber(b.ID)
	if aok && bok && an != bn {
		return an < bn
	}
	if aok != bok {
		return aok
	}
	if a.ID != b.ID {
		return a.ID < b.ID
	}
	return ia < ib
}

func trailingNumber(id string) (int, bool) {
	i := len(id)
	for i > 0 && id[i-1] >= '0' && id[i-1] <= '9' {
		i--
	}
	if i == len(id) {
		return 0, false
	}
	n, err := strconv.Atoi(id[i:])
	if err != nil {
		return 0, false
	}
	return n, true
}

func (s Snapshot) clone() Snapshot {
	next := Snapshot{
		Warehouses: s.Warehouses, // Immutable after import.
		Initial:    cloneMap(s.Initial),
		StockOrder: append([]string{}, s.StockOrder...),
		Requests:   make([]Request, len(s.Requests)),
	}
	for i, req := range s.Requests {
		next.Requests[i] = Request{
			Sources:   append([]Source(nil), req.Sources...),
			Warehouse: req.Warehouse,
			ID:        req.ID,
			Priority:  req.Priority,
			Items:     cloneMap(req.Items),
			ItemOrder: append([]string{}, req.ItemOrder...),
			Status:    req.Status,
			Deficit:   cloneMap(req.Deficit),
		}
	}
	return next
}

func cloneMap(in map[string]int) map[string]int {
	if in == nil {
		return map[string]int{}
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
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
