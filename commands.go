package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func cmdSearch(args []string) error {
	var p SearchParams
	p.Limit = 10
	p.Categories = "general"
	p.PageNo = 1

	var queryParts []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("-n requires a number")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("-n: invalid number %q", args[i])
			}
			p.Limit = n
		case "-e":
			i++
			if i >= len(args) {
				return fmt.Errorf("-e requires engine names")
			}
			p.Engines = args[i]
		case "-c":
			i++
			if i >= len(args) {
				return fmt.Errorf("-c requires a category")
			}
			p.Categories = args[i]
		case "-l":
			i++
			if i >= len(args) {
				return fmt.Errorf("-l requires a language code")
			}
			p.Language = args[i]
		case "-p":
			i++
			if i >= len(args) {
				return fmt.Errorf("-p requires a page number")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("-p: invalid number %q", args[i])
			}
			p.PageNo = n
		case "-t":
			i++
			if i >= len(args) {
				return fmt.Errorf("-t requires a time range")
			}
			p.TimeRange = args[i]
		case "-s":
			i++
			if i >= len(args) {
				return fmt.Errorf("-s requires a safesearch level")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("-s: invalid number %q", args[i])
			}
			p.SafeSearch = n
		default:
			queryParts = append(queryParts, args[i])
		}
	}

	p.Query = strings.Join(queryParts, " ")
	if p.Query == "" {
		return fmt.Errorf("no search query provided")
	}

	client, err := NewClient()
	if err != nil {
		return err
	}

	resp, err := client.Search(p)
	if err != nil {
		return err
	}

	if humanOutput {
		printSearchHuman(resp)
	} else {
		output(resp)
	}
	return nil
}

func cmdEngines() error {
	client, err := NewClient()
	if err != nil {
		return err
	}
	engines, err := client.Engines()
	if err != nil {
		return err
	}
	if humanOutput {
		printEnginesHuman(engines)
	} else {
		output(engines)
	}
	return nil
}

func cmdCategories() error {
	client, err := NewClient()
	if err != nil {
		return err
	}
	categories, err := client.Categories()
	if err != nil {
		return err
	}
	if humanOutput {
		printCategoriesHuman(categories)
	} else {
		output(categories)
	}
	return nil
}

func cmdConfig(args []string) error {
	if len(args) >= 3 && args[0] == "set" && args[1] == "url" {
		url := args[2]
		if err := saveConfig(Config{URL: url}); err != nil {
			return err
		}
		if humanOutput {
			fmt.Printf("Saved URL: %s\n", url)
		} else {
			output(map[string]string{"url": url, "status": "saved"})
		}
		return nil
	}

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	source := "config file"
	if os.Getenv("SX_URL") != "" {
		source = "SX_URL env var"
	}
	if humanOutput {
		printConfigHuman(cfg.URL, source)
	} else {
		output(map[string]string{"url": cfg.URL, "source": source})
	}
	return nil
}
