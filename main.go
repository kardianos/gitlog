package main

import (

	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
)

type Footer struct {
	ChangeID   string
	ReviewedOn string
	ReviewedBy string
}

type LogEntry struct {
	Author   string
	Date     string
	Subject  string
	Lines    []string
	Footer   Footer
}

const logTmpl = `
<!DOCTYPE html>
<title>{{.Title}} Log</title>

<h1>{{.Title}} LOG</h1>

<style>
* {
	font-family: sans-serif;
}
h1 {
	font-size: 16px;
}
.keys {
	font-size: 8px;
	padding-left: 20px;
}
div.subject {
	font-weight: bold;
	font-size: 12px;
}
div.lines {
	font-size: 10px;
}
@media print {
	@page {
		margin: 30px;
	}
	body {
		margin: 1in;
	}
}
hr {
	border: 1px solid black;
}
div.entry {
	break-inside: avoid-page;
}
</style>

{{range .EntryList}}<div class=entry>
<div class=subject>{{.Subject}}</div>

{{if .Lines}}<div class=lines>{{range .Lines}}<br>{{.}}{{end}}</div>{{end}}

<div class="keys">
	<div><b>Date:</b> {{.Date}}</div>
	<div><b>Author:</b> {{.Author}}</div>
	{{if .Footer.ChangeID}}<div><strong>Change-Id:</strong> {{.Footer.ChangeID}}</div>{{end}}
	{{if .Footer.ReviewedOn}}<div><strong>Reviewed-on:</strong> <a href="{{.Footer.ReviewedOn}}">{{.Footer.ReviewedOn}}</a></div>{{end}}
	{{if .Footer.ReviewedBy}}<div><strong>Reviewed-by:</strong> {{.Footer.ReviewedBy}}</div>{{end}}
</div>
<hr>
</div>{{end}}
`

func main() {
	days := flag.Int("days", 30, "number of days back from now")
	root := flag.String("root", ".", "root of the git repo")
	title := flag.String("title", "", "log title")
	flag.Parse()

	repo, err := git.PlainOpen(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening repository: %v\n", err)
		os.Exit(1)
	}

	since := time.Now().AddDate(0, 0, -*days)
	logOpts := &git.LogOptions{Since: &since}
	iter, err := repo.Log(logOpts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting log: %v\n", err)
		os.Exit(1)
	}

	var entries []LogEntry
	for {
		commit, err := iter.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error iterating log: %v\n", err)
			continue
		}

		author := commit.Author.Name + " <" + commit.Author.Email + ">"
		date := commit.Author.When.Format(time.DateOnly)

		lines := strings.Split(commit.Message, "\n")
		subject := strings.TrimSpace(lines[0])
		footers, lines := parseFooters(lines[1:])

		var hasValue bool
		for _, line := range lines {
			if len(line) == 0 {
				continue
			}
			hasValue = true
		}
		if !hasValue {
			lines = nil
		}

		entry := LogEntry{
			Author:   author,
			Date:     date,
			Subject:  subject,
			Lines: lines,
			Footer:   footers,
		}
		entries = append(entries, entry)
	}
	tv := struct {
		Title string
		EntryList []LogEntry
	}{
		Title: *title,
		EntryList: entries,
	}

	tmpl := template.Must(template.New("log").Parse(logTmpl))
	err = tmpl.Execute(os.Stdout, tv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error executing template: %v\n", err)
		os.Exit(1)
	}
}

func parseFooters(lines []string) (Footer, []string) {
	var next []string
	f := Footer{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			next = append(next, line)
			continue
		}
		prefix, value, ok := strings.Cut(line, ":")
		if !ok {
			next = append(next, line)
			continue
		}
		value = strings.TrimSpace(value)
		switch prefix {
		default:
			next = append(next, line)
		case "Change-Id":
			f.ChangeID = value
		case "Reviewed-on":
			f.ReviewedOn = value
		case "Reviewed-by":
			f.ReviewedBy = value
		}
	}
	return f, next
}
