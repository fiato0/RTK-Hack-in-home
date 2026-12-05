package session

import (
	"context"
	"errors"
	"sync"
	"time"

	"rtk-hack-in-home/internal/domain"
)

// ErrNoDataset is returned when cancel or export runs before a successful import.
var ErrNoDataset = errors.New("набор не загружен")

// Store keeps a single dispatcher session in memory.
// A failed import does not replace the loaded snapshot.
type Store struct {
	mu         sync.Mutex
	loaded     bool
	snap       domain.Snapshot
	operations []Operation
}

func New() *Store {
	return &Store{}
}

func (s *Store) Import(ctx context.Context, raw []byte) (domain.State, error) {
	if err := ctx.Err(); err != nil {
		return domain.State{}, err
	}
	ds, err := domain.Parse(raw)
	if err != nil {
		return domain.State{}, err
	}
	snap := domain.NewSnapshot(ds)
	view := snap.View()

	s.mu.Lock()
	s.snap = snap
	s.loaded = true
	s.push(Operation{
		At:     time.Now(),
		Kind:   "import",
		Result: describeImport(view, ds.Restore),
	})
	s.mu.Unlock()
	return view, nil
}

func (s *Store) State(ctx context.Context) (domain.State, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.State{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded {
		return emptyState(), false, nil
	}
	return s.snap.View(), true, nil
}

func (s *Store) Cancel(ctx context.Context, id string) (domain.State, error) {
	if err := ctx.Err(); err != nil {
		return domain.State{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded {
		return domain.State{}, ErrNoDataset
	}
	before := s.snap.View()
	next, err := s.snap.Cancel(id)
	if err != nil {
		return domain.State{}, err
	}
	s.snap = next
	after := next.View()
	s.push(Operation{
		At:        time.Now(),
		Kind:      "cancel",
		RequestID: id,
		Result:    describeCancel(id, before, after),
	})
	return after, nil
}

func (s *Store) Clear(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded {
		return ErrNoDataset
	}
	s.snap = domain.Snapshot{}
	s.loaded = false
	s.push(Operation{
		At:     time.Now(),
		Kind:   "clear",
		Result: "Список заявок очищен.",
	})
	return nil
}

func (s *Store) History(ctx context.Context) ([]Operation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Operation, len(s.operations))
	copy(out, s.operations)
	return out, nil
}

func (s *Store) Export(ctx context.Context) (domain.State, error) {
	st, ok, err := s.State(ctx)
	if err != nil {
		return domain.State{}, err
	}
	if !ok {
		return domain.State{}, ErrNoDataset
	}
	return st, nil
}

func emptyState() domain.State {
	return domain.State{
		Requests: []domain.RequestView{},
		Stock:    map[string]domain.StockView{},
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
