package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"rtk-hack-in-home/internal/httpapi"
	"rtk-hack-in-home/internal/session"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	web := flag.String("web", ".", "directory with the frontend files")
	flag.Parse()

	// Postgres later: httpapi.New(storage.NewPostgres(dsn), *web).
	// That adapter stores the DSN and does not open a connection.
	server := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.New(session.New(), *web),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("dispatcher UI and API on %s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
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
