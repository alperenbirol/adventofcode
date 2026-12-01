package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"golang.org/x/net/html"
)

const baseURL = "https://adventofcode.com"

func main() {
	now := time.Now()
	year := flag.Int("year", now.Year(), "puzzle year")
	day := flag.Int("day", now.Day(), "puzzle day")
	out := flag.String("out", ".", "root output directory")
	flag.Parse()
	log.SetFlags(0)

	session := loadSession(*out)
	pageURL := fmt.Sprintf("%s/%d/day/%d", baseURL, *year, *day)

	body, err := get(pageURL, session)
	if err != nil {
		log.Fatal(err)
	}
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		log.Fatal(err)
	}

	articles := findAll(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == "article" && hasClass(n, "day-desc")
	})
	if len(articles) == 0 {
		log.Fatalf("no puzzle description found at %s (not released yet?)", pageURL)
	}

	title := puzzleTitle(articles[0])
	dir := filepath.Join(*out, fmt.Sprint(*year), fmt.Sprintf("%d-%s", *day, sanitize(title)))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}

	var md strings.Builder
	fmt.Fprintf(&md, "# Day %d: %s\n\n<%s>\n", *day, title, pageURL)
	for _, a := range articles {
		md.WriteString("\n")
		part, err := toMarkdown(a)
		if err != nil {
			log.Fatal(err)
		}
		md.WriteString(strings.TrimSpace(part))
		md.WriteString("\n")
	}
	readme := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readme, []byte(md.String()), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", readme)

	if err := scaffold(dir, *year, *day); err != nil {
		log.Fatal(err)
	}

	if session == "" {
		fmt.Println("no session cookie (AOC_SESSION or .aoc-session); skipping input")
		return
	}
	input, err := get(pageURL+"/input", session)
	if err != nil {
		log.Fatal(err)
	}
	inputPath := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(inputPath, input, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", inputPath)
}

const mainTemplate = `package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")
}
`

// scaffold sets up a Go module in dir with a hello-world main package per
// puzzle part (part1/, part2/). Existing files are left untouched so
// re-fetching never clobbers a solution.
func scaffold(dir string, year, day int) error {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); os.IsNotExist(err) {
		if err := goCmd(dir, "mod", "init", fmt.Sprintf("aoc/%d/day%d", year, day)); err != nil {
			return err
		}
		// link the shared packages in tools/common (dir is <out>/<year>/<day>)
		if err := goCmd(dir, "mod", "edit", "-require=aoc/common@v0.0.0", "-replace=aoc/common=../../tools/common"); err != nil {
			return err
		}
	}
	for _, part := range []string{"part1", "part2"} {
		mainPath := filepath.Join(dir, part, "main.go")
		if _, err := os.Stat(mainPath); !os.IsNotExist(err) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(mainPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(mainPath, []byte(mainTemplate), 0o644); err != nil {
			return err
		}
		fmt.Println("wrote", mainPath)
	}
	return nil
}

func goCmd(dir string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

func loadSession(root string) string {
	if s := os.Getenv("AOC_SESSION"); s != "" {
		return strings.TrimSpace(s)
	}
	if b, err := os.ReadFile(filepath.Join(root, ".aoc-session")); err == nil {
		return strings.TrimSpace(string(b))
	}
	return ""
}

func get(url, session string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "aoc-fetch (personal tool for fetching, not automated)")
	if session != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: session})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s: %s", url, resp.Status, strings.TrimSpace(string(b)))
	}
	return b, nil
}

var titleRe = regexp.MustCompile(`---\s*Day\s+\d+:\s*(.*?)\s*---`)

func puzzleTitle(article *html.Node) string {
	h2 := findAll(article, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "h2" })
	if len(h2) > 0 {
		if m := titleRe.FindStringSubmatch(textOf(h2[0])); m != nil {
			return m[1]
		}
	}
	return "Untitled"
}

func sanitize(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return -1
		}
		return r
	}, s)
	return strings.TrimRight(strings.TrimSpace(s), ".")
}

func toMarkdown(article *html.Node) (string, error) {
	for _, h2 := range findAll(article, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "h2" }) {
		t := textOf(h2)
		if titleRe.MatchString(t) {
			t = "Part One"
		}
		for h2.FirstChild != nil {
			h2.RemoveChild(h2.FirstChild)
		}
		h2.AppendChild(&html.Node{Type: html.TextNode, Data: strings.TrimSpace(strings.Trim(strings.TrimSpace(t), "-"))})
	}
	md, err := htmltomarkdown.ConvertNode(article, converter.WithDomain(baseURL))
	return string(md), err
}

func findAll(n *html.Node, match func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if match(n) {
			out = append(out, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return out
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textOf(c))
	}
	return b.String()
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == class {
			return true
		}
	}
	return false
}
