package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var humanOutput bool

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

func printSearchHuman(resp *SearchResponse) {
	pad := 60 - len(resp.Query)
	if pad < 2 {
		pad = 2
	}
	fmt.Printf("%s%s%d results\n\n", resp.Query, strings.Repeat(" ", pad), len(resp.Results))

	for i, r := range resp.Results {
		fmt.Printf("%d. %s\n", i+1, r.Title)
		fmt.Printf("   %s\n", r.URL)
		if r.Content != "" {
			fmt.Printf("   %s\n", r.Content)
		}
		fmt.Printf("   [%s]  score: %.1f\n", strings.Join(r.Engines, ", "), r.Score)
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
