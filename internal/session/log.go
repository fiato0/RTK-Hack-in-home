package session

import (
	"strconv"
	"strings"
	"time"

	"rtk-hack-in-home/internal/domain"
)

const maxOperations = 100

// Operation is one completed dispatcher action. Newest entries stay first.
type Operation struct {
	At        time.Time `json:"at"`
	Kind      string    `json:"kind"`
	RequestID string    `json:"requestId,omitempty"`
	Result    string    `json:"result"`
}

func (s *Store) push(op Operation) {
	s.operations = append([]Operation{op}, s.operations...)
	if len(s.operations) > maxOperations {
		s.operations = s.operations[:maxOperations]
	}
}

func describeImport(view domain.State, restored bool) string {
	if restored {
		return "Загружен набор из " + countRequests(len(view.Requests)) + ". Статусы сохранены из файла."
	}
	return "Загружен набор из " + countRequests(len(view.Requests)) + ". Резерв: " + joinIDs(idsByStatus(view, domain.StatusReserved)) + ". Ожидают: " + joinIDs(idsByStatus(view, domain.StatusWaiting)) + "."
}

func describeCancel(id string, before, after domain.State) string {
	var gained []string
	for _, req := range after.Requests {
		if statusByID(before, req.ID) == domain.StatusWaiting && req.Status == domain.StatusReserved {
			gained = append(gained, req.ID)
		}
	}
	if len(gained) == 0 {
		return "Снят резерв " + id + ". Освободившиеся материалы никому не подошли."
	}
	return "Снят резерв " + id + ". Резерв получили " + strings.Join(gained, ", ") + "."
}

func idsByStatus(view domain.State, status domain.Status) []string {
	var ids []string
	for _, req := range view.Requests {
		if req.Status == status {
			ids = append(ids, req.ID)
		}
	}
	return ids
}

func statusByID(view domain.State, id string) domain.Status {
	for _, req := range view.Requests {
		if req.ID == id {
			return req.Status
		}
	}
	return ""
}

func joinIDs(ids []string) string {
	if len(ids) == 0 {
		return "нет"
	}
	return strings.Join(ids, ", ")
}

func countRequests(n int) string {
	word := "заявок"
	if mod10, mod100 := n%10, n%100; mod10 == 1 && mod100 != 11 {
		word = "заявки"
	}
	return strconv.Itoa(n) + " " + word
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
