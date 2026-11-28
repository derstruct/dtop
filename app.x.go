// Managed by GoX v0.4.0

//line app.gox:1
package main

import _ "embed"

import "github.com/doors-dev/gox"

// The page is self contained: stylesheets and icon are compiled in and served
// as hash named, cacheable resources, so there is no CDN and no static server.
var (
	//go:embed assets/terminal.css
	terminalCSS []byte
	//go:embed assets/dtop.css
	dtopCSS []byte
	//go:embed assets/ico.png
	icon []byte
)

type App struct {
	m *monitor
}

// Main is the original index.html, with the template placeholders replaced by
// bound fragments. Everything outside those fragments renders once.
//line app.gox:24
func (a App) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Raw("<!doctype html>"); if __e != nil { return }
		__e = __c.Init("html"); if __e != nil { return }
		{
//line app.gox:26
			__e = __c.Set("lang", "en"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("head"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("meta"); if __e != nil { return }
				{
//line app.gox:28
					__e = __c.Set("charset", "utf-8"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("meta"); if __e != nil { return }
				{
//line app.gox:29
					__e = __c.Set("name", "viewport"); if __e != nil { return }
//line app.gox:29
					__e = __c.Set("content", "width=device-width, initial-scale=1"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("title"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Text("dtop"); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.InitVoid("link"); if __e != nil { return }
				{
//line app.gox:35
					__e = __c.Set("href", icon); if __e != nil { return }
//line app.gox:35
					__e = __c.Set("rel", "icon"); if __e != nil { return }
//line app.gox:35
					__e = __c.Set("type", "image/png"); if __e != nil { return }
					__e = __c.Set("cache", true); if __e != nil { return }
//line app.gox:35
					__e = __c.Set("name", "ico.png"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("link"); if __e != nil { return }
				{
//line app.gox:36
					__e = __c.Set("href", terminalCSS); if __e != nil { return }
//line app.gox:36
					__e = __c.Set("rel", "stylesheet"); if __e != nil { return }
//line app.gox:36
					__e = __c.Set("name", "terminal.css"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("link"); if __e != nil { return }
				{
//line app.gox:37
					__e = __c.Set("href", dtopCSS); if __e != nil { return }
//line app.gox:37
					__e = __c.Set("rel", "stylesheet"); if __e != nil { return }
//line app.gox:37
					__e = __c.Set("name", "dtop.css"); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("body"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("main"); if __e != nil { return }
				{
//line app.gox:40
					__e = __c.Set("class", "container"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("h1"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line app.gox:41
						__e = __c.Many("SERVER: ", a.m.Host); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.InitVoid("hr"); if __e != nil { return }
					{
					}
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("section"); if __e != nil { return }
					{
//line app.gox:43
						__e = __c.Set("id", "metrics"); if __e != nil { return }
//line app.gox:43
						__e = __c.Set("aria-live", "polite"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line app.gox:44
						__e = __c.Any(a.m.CPU.Bind(a.cpu)); if __e != nil { return }
//line app.gox:45
						__e = __c.Any(a.m.RAM.Bind(a.ram)); if __e != nil { return }
//line app.gox:46
						__e = __c.Any(a.m.Disk.Bind(a.disk)); if __e != nil { return }
//line app.gox:47
						__e = __c.Any(a.m.Net.Bind(a.network)); if __e != nil { return }
						__e = __c.InitVoid("hr"); if __e != nil { return }
						{
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("h2"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Text("Processes"); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line app.gox:50
						__e = __c.Any(a.m.Processes.Bind(a.processes)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.InitVoid("hr"); if __e != nil { return }
					{
					}
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("small"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Text("updates every second"); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line app.gox:57
}

//line app.gox:59
func (a App) cpu(value int) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line app.gox:60
		__e = __c.Any(gauge("CPU", value)); if __e != nil { return }
	return })
//line app.gox:61
}

//line app.gox:63
func (a App) ram(value int) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line app.gox:64
		__e = __c.Any(gauge("RAM", value)); if __e != nil { return }
	return })
//line app.gox:65
}

//line app.gox:67
func (a App) disk(value int) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line app.gox:68
		__e = __c.Any(gauge("DISK", value)); if __e != nil { return }
	return })
//line app.gox:69
}

// gauge is the original's "LABEL bar 42%" line. The spans keep the columns
// aligned as the numbers change width.
//line app.gox:73
func gauge(label string, value int) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("p"); if __e != nil { return }
		{
//line app.gox:74
			__e = __c.Set("class", "metric"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line app.gox:75
				__e = __c.Set("class", "metric-label"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line app.gox:75
				__e = __c.Any(label); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line app.gox:76
				__e = __c.Set("class", "metric-bar"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line app.gox:76
				__e = __c.Any(terminalBar(value)); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line app.gox:77
				__e = __c.Set("class", "metric-value"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line app.gox:77
				__e = __c.Many(value, "%"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line app.gox:79
}

//line app.gox:81
func (a App) network(r rates) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("p"); if __e != nil { return }
		{
//line app.gox:82
			__e = __c.Set("class", "metric"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line app.gox:83
				__e = __c.Set("class", "metric-label"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Text("NET"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line app.gox:84
				__e = __c.Set("class", "metric-net"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line app.gox:84
				__e = __c.Many("↓ ", r.Down, "  ↑ ", r.Up); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line app.gox:86
}

//line app.gox:88
func (a App) processes(rows []Process) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("table"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("thead"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("tr"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("th"); if __e != nil { return }
					{
//line app.gox:92
						__e = __c.Set("align", "left"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Text("COMMAND"); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("th"); if __e != nil { return }
					{
//line app.gox:93
						__e = __c.Set("align", "right"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Text("CPU"); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("th"); if __e != nil { return }
					{
//line app.gox:94
						__e = __c.Set("align", "right"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Text("MEMORY"); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("tbody"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
//line app.gox:98
				for _, p := range rows {
					__e = __c.Init("tr"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("td"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line app.gox:100
							__e = __c.Any(p.Name); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("td"); if __e != nil { return }
						{
//line app.gox:101
							__e = __c.Set("align", "right"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line app.gox:101
							__e = __c.Any(p.CPU); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("td"); if __e != nil { return }
						{
//line app.gox:102
							__e = __c.Set("align", "right"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line app.gox:102
							__e = __c.Any(p.Memory); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line app.gox:107
}
