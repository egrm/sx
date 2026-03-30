package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
)

var jsonOutput bool

func output(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		exitError(err)
	}
}

func exitError(err error) {
	data, _ := json.Marshal(map[string]string{"error": err.Error()})
	fmt.Fprintln(os.Stderr, string(data))
	os.Exit(1)
}

func printSearchMarkdown(resp *SearchResponse) {
	for i, r := range resp.Results {
		title := r.Title
		if title == "" {
			title = r.URL
		}
		fmt.Printf("- [%s](%s)\n", escapeMarkdown(title), r.URL)
		meta := resultMeta(r)
		if meta != "" {
			fmt.Printf("  %s\n", meta)
		}
		if r.Content != "" {
			fmt.Printf("  %s\n", r.Content)
		}
		if i < len(resp.Results)-1 {
			fmt.Println()
		}
	}

	if len(resp.Answers) > 0 {
		fmt.Printf("\nAnswers: %s\n", strings.Join(resp.Answers, "; "))
	}
	if len(resp.Suggestions) > 0 {
		fmt.Printf("\nSuggestions: %s\n", strings.Join(resp.Suggestions, ", "))
	}
	if len(resp.Corrections) > 0 {
		fmt.Printf("\nCorrections: %s\n", strings.Join(resp.Corrections, ", "))
	}
}

func resultMeta(r Result) string {
	parts := []string{domainForURL(r.URL)}
	if r.Published != "" {
		parts = append(parts, "published: "+r.Published)
	}
	return strings.Join(parts, " | ")
}

func domainForURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Host
}

func escapeMarkdown(s string) string {
	replacer := strings.NewReplacer("[", "\\[", "]", "\\]", "(", "\\(", ")", "\\)")
	return replacer.Replace(s)
}

func printEnginesHuman(engines []Engine) {
	for _, e := range engines {
		fmt.Printf("%-30s [%s]\n", e.Name, strings.Join(e.Categories, ", "))
	}
}

func printCategoriesHuman(categories []string) {
	for _, c := range categories {
		fmt.Println(c)
	}
}

func printConfigHuman(url, source string) {
	fmt.Printf("URL:    %s\n", url)
	fmt.Printf("Source: %s\n", source)
}
