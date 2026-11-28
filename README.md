# dtop

htop for the web, in [Doors](https://github.com/doors-dev/doors).

A port of [Build htop for the Web with Go + Datastar](https://packagemain.tech/p/golang-datastar)
by Alex Pliutau ([original source](https://github.com/plutov/packagemain/tree/main/dtop)).
Same dashboard, same metrics code — CPU, RAM, disk, network rates and the six busiest
processes, refreshed every second. What changes is the transport: no SSE endpoint and no
client-side framework, just server-side reactive state.

## Run

```sh
git clone git@github.com:derstruct/dtop.git
cd dtop
go build -o dtop .
./dtop            # http://localhost:8080
```

Single binary: terminal.css, the app stylesheet and the icon are embedded with `go:embed` and
served as hash-named, cacheable resources.

## Files

```
main.go     flags, the monitor, the Doors app, the server
monitor.go  the metrics source, the derived beams, the collector goroutine
metrics.go  the original's collection code, unchanged apart from the notes below
app.gox     the original's index.html, with its placeholders bound to metrics
app.x.go    generated from app.gox — never edit
assets/     terminal.css, dtop.css, ico.png
```

## What changed from the Datastar version

The collection code is his. What the port changes is who collects and what travels to the
browser.

**One monitor, every page subscribed to it.** In the original the ticker lives inside the
`/events` handler, so each open browser runs its own collection loop: two tabs mean two
`collectMetrics()` calls per second, two `netstat` forks, and two writers into the same package
level `networkState` and `processState`. The network rate denominator stops being one second and
becomes "time since whichever tab sampled last". Here `newMonitor` starts a single goroutine for
the whole process and publishes into one `doors.Source[Metrics]`; a new page instance only
subscribes to it. Ten tabs cost ten subscriptions and zero extra sampling, and every one of them
shows the same numbers from the same reading.

```
original                          this port
  browser 1 -> /events -> ticker    browser 1 ---.
  browser 2 -> /events -> ticker    browser 2 ----+-> beams -> one Source <- one ticker
  browser 3 -> /events -> ticker    browser 3 ---'
```

**Values bound to the elements they change.** The original serialises the whole `#metrics`
element on every tick — three gauges, the network line, the entire process table — and patches it
wholesale, whether or not anything moved. Here each displayed value is its own derived beam bound
to its own fragment, so a tick updates only what changed: the CPU line when its integer moves, the
table only when a printed column does. On an idle machine the disk line can go minutes without a
single update, and the table holds still because the `cpuValue` sort key never reaches the page to
drift.

Also:

- **No client code.** No `data-init`, no CDN script, no `metricsFragment` string builder — Doors
  owns the transport and the DOM patching.
- **Page loads don't sample.** The original's home handler runs `collectMetrics()`, so every
  load waits on a 100 ms CPU sample and a process scan. Here the page renders the monitor's
  latest reading.
- **`metrics.go` edits.** `processes` drops cache entries for pids that exited, since one process
  now holds that cache for the server's lifetime, and it clears `cpuValue` once the rows are
  ordered so readings that print the same compare equal.

The visible page is deliberately the same, down to the 20-cell `█`/`░` gauge, truncated integer
percentages, the six process rows and the tail-truncated command column. The metric lines wrap
their parts in spans and the table uses a fixed layout, so columns hold still as values change
width.

## Working on the template

`app.gox` is the template; `app.x.go` is generated from it and is committed, so
building the project needs nothing but Go.

The [GoX editor extension](https://github.com/doors-dev/gox) runs the language
server, which regenerates on save — that is the normal workflow. Without it,
run the CLI after editing the template:

```sh
gox fmt && gox gen && go build ./...
```
