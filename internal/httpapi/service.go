package httpapi

import (
	"context"

	"rtk-hack-in-home/internal/domain"
	"rtk-hack-in-home/internal/session"
)

// Service is the application port used by HTTP handlers.
// The memory store implements it now; another storage can replace it
// without changing routes.
type Service interface {
	Import(ctx context.Context, raw []byte) (domain.State, error)
	State(ctx context.Context) (domain.State, bool, error)
	Cancel(ctx context.Context, id string) (domain.State, error)
	Export(ctx context.Context) (domain.State, error)
	Clear(ctx context.Context) error
	History(ctx context.Context) ([]session.Operation, error)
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
