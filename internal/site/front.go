package site

import (
	"bytes"
	"html/template"
	"strings"

	"github.com/ikechukwuifeanyi/harmattan/internal/look"
)

// Menu is the website's own bar. The program has a shorter one.
func Menu(here, root string) []look.Link {
	d := root + "docs/"
	bar := []look.Link{{Text: "Documentation", Href: d, Here: here == "docs"}}
	for _, l := range [][2]string{{"Rules", "rules"}, {"Commands", "commands"}, {"API", "api"}, {"Agents", "agents"}} {
		bar = append(bar, look.Link{Text: l[0], Href: d + l[1], Here: here == "docs/"+l[1]})
	}
	return append(bar, look.Link{Text: "Resources", Sub: []look.Link{{Text: "Changelog", Href: root + "changelog", Here: here == "changelog"}, {Text: "Roadmap", Href: root + "roadmap", Here: here == "roadmap"}, {Text: "Support", Href: root + "support", Here: here == "support"}, {Text: "Exercises", Href: d + "exercises"}, {Text: "Practice server", Href: d + "practice-server"}, {Text: "Clinic simulator", Href: d + "clinic-simulator"}}})
}

// Proof is what other people say about Harmattan. The published site shows none until its owners agree to it.
type Proof struct {
	Names, Words string // the line under each heading
	Logos        [][]block
	Crowd        []block
	Quotes       [][]block
}

type column struct {
	Title string
	Cards []block
}

var plans = []column{
	{"In version 1.0", []block{{Title: "Nigeria Core built in", Text: "Referrals, laboratory, pharmacy, insurance and devices, offline"}, {Title: "Medicine and insurance rules", Text: "Dispensing, stock, cover and claims"}, {Title: "Practice exchange", Text: "Downtime, delay and lost answers on demand"}, {Title: "Clinic simulator", Text: "Nine clinic situations from one seed"}, {Title: "Readiness report", Text: "What your software can prove, what failed and what is coming"}, {Title: "Checks for AI agents", Text: "A local MCP server with fixed rules"}, {Title: "Marked lines in the checker", Text: "See exactly where a record goes wrong"}, {Title: "Install, update and repair", Text: "One line to install, one to update, one to find what is wrong"}, {Title: "A page for a team", Text: "On your server, in containers or in the cloud"}}},
	{"Next", []block{{Title: "A run against the national sandbox", Text: "Test each release where Nigerian systems will connect"}, {Title: "OpenMRS on a running system", Text: "Prove the OpenMRS guide end to end"}, {Title: "Windows in daily use", Text: "Beyond the installer test that runs on every change"}}},
	{"In planning", []block{{Title: "Maternity records"}, {Title: "Laboratory results and referrals"}, {Title: "HIV, TB and malaria programmes"}, {Title: "A mock insurer that answers claims", Text: "Once a national claim format exists to follow"}, {Title: "NAFDAC and HMO number checks", Text: "Once an official format is public"}, {Title: "Facility numbers", Text: "Once a national format is public"}}},
}

// front builds the pages about the project itself.
func (s *Site) front(out Files) error {
	help := []block{
		{Title: "Explore the docs", Text: "Guides, commands and every rule, with examples you can copy.", Link: "Open the documentation", Href: "docs/", Code: "M6 3h9l4 4v14H6zM9 11h7M9 15h7M9 7h3"},
		{Title: "Fix a flagged record", Text: "See what each answer means, and what to do next.", Link: "Read the answers", Href: "docs/answers", Code: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM8.500 12l2.500 2.500 4.500-5"},
		{Title: "Report a wrong rule", Text: "Write it up with an invented example. Nothing is sent until you share it.", Link: "Write a report", Href: "docs/commands#wrong", Code: "M5 21V4h11l-2 4 2 4H5"},
		{Title: "Learn by doing", Text: "Eight short exercises on Nigerian records, for students and new developers.", Link: "Start the exercises", Href: "docs/exercises", Code: "M12 4 2 9l10 5 10-5zM6 11.500V17c3 2.500 9 2.500 12 0v-5.500"},
	}
	if s.Source != "" {
		help[3] = block{Title: "GitHub issues", Text: "Known problems, ideas and requests from everyone who uses it.", Link: "Go to the issue tracker", Href: strings.TrimSuffix(s.Source, "/") + "/issues", Code: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM12 8v5M12 16v.500"}
	}
	for _, p := range []struct {
		name, title, about string
		view               *template.Template
		with               any
	}{
		{"changelog", "Changelog | Harmattan", "What changed in Harmattan, and when: new rules for Nigerian health records, commands and pages.", changelog, s.log()},
		{"roadmap", "Roadmap | Harmattan", "What Harmattan delivered, what comes next, and what is in planning for Nigerian FHIR testing.", roadmap, plans},
		{"support", "Support | Harmattan", "Get help with Harmattan: search the documentation, understand an answer or report a wrong rule.", support, map[string]any{"Help": help, "Questions": questions}},
	} {
		var body bytes.Buffer
		if err := p.view.Execute(&body, p.with); err != nil {
			return err
		}
		if err := s.put(out, p.name, "", look.Page{Title: p.title, Description: p.about, Body: template.HTML(body.String()), Menu: s.Menu(p.name, ""), Class: "front", Styles: []string{"home.css"}, Scripts: []string{"docs.js"}}); err != nil {
			return err
		}
	}
	return nil
}

// log turns the changelog's releases into the page's words and links.
func (s *Site) log() any {
	type group struct {
		Name string
		News []template.HTML
	}
	type release struct {
		Title, When, Link, About string
		Groups                   []group
	}
	var all []release
	md := &markdown{link: func(to string) (string, bool) { return to, true }}
	for _, r := range s.Changes {
		one := release{Title: "Version " + r.Version, When: r.When(), About: r.About}
		if s.Source != "" && r.Date != "" {
			one.Link = s.Source + "/releases/tag/v" + r.Version
		}
		for _, g := range r.Groups {
			next := group{Name: g.Name}
			for _, n := range g.News {
				next.News = append(next.News, template.HTML(md.inline(n)))
			}
			one.Groups = append(one.Groups, next)
		}
		all = append(all, one)
	}
	return all
}

func parse(text string) *template.Template {
	return template.Must(template.New("front").Funcs(template.FuncMap{"count": func(c []block) int { return len(c) }}).Parse(strings.TrimSpace(text)))
}

var changelog = parse(`
<main id="main"><header class="title"><h1>Changelog</h1><p class="lead">New rules, new commands and fixes, newest first.</p><p class="strip"><span>Looking for what comes next?</span><a href="roadmap">See the roadmap</a></p></header>
<ol class="log">{{range .}}<li><div class="when"><h2>{{.Title}}</h2><p>{{.When}}</p>{{with .Link}}<p><a href="{{.}}">Download it</a></p>{{end}}</div><span class="knot" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M12 3v5M12 16v5M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8z"/></svg></span><div class="news">{{with .About}}<p>{{.}}</p>{{end}}{{range .Groups}}<h3>{{.Name}}</h3><ul>{{range .News}}<li>{{.}}</li>{{end}}</ul>{{end}}</div></li>{{end}}</ol></main>`)

var roadmap = parse(`
<main id="main"><header class="title"><h1>Roadmap</h1><p class="lead">What we finished, what we do next, and what waits for evidence. For every change so far, read the <a href="changelog">changelog</a>.</p></header>
<div class="lanes">{{range .}}<section><h2>{{.Title}} <span>{{count .Cards}}</span></h2><ul>{{range .Cards}}<li><strong>{{.Title}}</strong>{{with .Text}}<p>{{.}}</p>{{end}}</li>{{end}}</ul></section>{{end}}</div><p class="beneath soft">Plans change. This page is for information, not a promise.</p></main>`)

var support = parse(`
<main id="main"><header class="title"><h1>Need some help?</h1><p class="lead">Search the documentation, <a href="docs/#ask">ask AI</a>, understand an answer, or report a rule that looks wrong.</p>
<div class="search" role="search"><label class="hide" for="q">Search guides, rules and commands</label><input type="search" id="q" data-at="docs/" placeholder="Search guides, rules and commands" autocomplete="off"><p id="found" role="status" class="soft"></p><ul id="hits"></ul></div></header>
<ul class="help">{{range .Help}}<li><svg viewBox="0 0 24 24" aria-hidden="true"><path d="{{.Code}}"/></svg><h2>{{.Title}}</h2><p>{{.Text}}</p><a href="{{.Href}}">{{.Link}}</a></li>{{end}}</ul>
<section class="middle"><h2>Frequently asked questions</h2><div class="asked">{{range $i, $q := .Questions}}<details name="faq"{{if eq $i 0}} open{{end}}><summary>{{.Title}}</summary><p>{{.Text}}</p></details>{{end}}</div></section></main>`)
