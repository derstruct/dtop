// Command dtop serves an htop style view of the host as a live web page.
//
// It is a port of https://packagemain.tech/p/golang-datastar to Doors: the
// metrics code is the original's, the SSE plumbing is gone. Instead of a
// ticker per connection patching #metrics over SSE, one goroutine publishes
// Metrics into a doors.Source and Doors re-renders the fragments that changed.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	m := newMonitor(context.Background(), time.Second)

	app := doors.NewApp(
		func(context.Context, doors.Request) gox.Comp {
			return App{m: m}
		},
		// Safari drops a Secure session cookie on plain http://localhost.
		doors.WithConf(doors.Conf{ServerSessionCookieNoSecure: true}),
	)

	log.Printf("dtop listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, app))
}
