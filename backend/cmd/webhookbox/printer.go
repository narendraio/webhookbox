package main

import (
	"fmt"
	"os"
	"time"
)

type printer struct{ color bool }

func newPrinter() *printer {
	fi, err := os.Stdout.Stat()
	color := err == nil && fi.Mode()&os.ModeCharDevice != 0 && os.Getenv("NO_COLOR") == ""
	return &printer{color: color}
}

func (p *printer) paint(code, s string) string {
	if !p.color {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p *printer) banner(pr project, only *endpoint, all []endpoint, target string) {
	fmt.Println(p.paint("1", "WebhookBox") + " · project " + pr.Name)
	if only != nil {
		fmt.Printf("  %s %s\n", p.paint("2", "from"), only.URL)
	} else {
		fmt.Printf("  %s all %d endpoints\n", p.paint("2", "from"), len(all))
	}
	fmt.Printf("  %s %s\n", p.paint("2", "  to"), target)
	fmt.Println(p.paint("2", "  Press Ctrl+C to stop."))
	fmt.Println()
}

func (p *printer) info(msg string) {
	fmt.Println(p.paint("2", time.Now().Format("15:04:05")+"  "+msg))
}

func (p *printer) warn(msg string) {
	fmt.Println(p.paint("33", time.Now().Format("15:04:05")+"  "+msg))
}

func (p *printer) result(ev eventDetail, target string, r forwardResult) {
	ts := p.paint("2", time.Now().Format("15:04:05"))
	method := fmt.Sprintf("%-6s", ev.Method)
	if r.Err != nil {
		fmt.Printf("%s  %s %s  %s %s\n", ts, method, ev.Path, p.paint("31", "✗"), r.Err)
		return
	}
	code := "32"
	switch {
	case r.Status >= 500:
		code = "31"
	case r.Status >= 400:
		code = "33"
	}
	fmt.Printf("%s  %s %s  → %s %s\n", ts, method, ev.Path,
		p.paint(code, fmt.Sprint(r.Status)), p.paint("2", fmt.Sprintf("%dms  %s", r.Duration.Milliseconds(), target)))
}
