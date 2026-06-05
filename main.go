package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"golang.org/x/term"
)

var defaultFields = []string{"name", "mana_cost", "type_line", "power", "toughness"}

var allFields = map[string]func(Card) string{
	"name":           func(c Card) string { return c.Name },
	"mana_cost":      func(c Card) string { return c.ManaCost },
	"type_line":      func(c Card) string { return c.TypeLine },
	"rarity":         func(c Card) string { return c.Rarity },
	"oracle_text":    func(c Card) string { return c.OracleText },
	"power":          func(c Card) string { return c.Power },
	"toughness":      func(c Card) string { return c.Toughness },
	"color_identity": func(c Card) string { return strings.Join(c.ColorIdentity, ", ") },
	"set_name":       func(c Card) string { return c.SetName },
	"released_at":    func(c Card) string { return c.ReleasedAt },
	"price_usd":      func(c Card) string { return c.Prices.USD },
	"price_eur":      func(c Card) string { return c.Prices.EUR },
	"price_tix":      func(c Card) string { return c.Prices.TIX },
	"image_small":    func(c Card) string { return c.ImageURIs.Small },
	"image_normal":   func(c Card) string { return c.ImageURIs.Normal },
	"image_large":    func(c Card) string { return c.ImageURIs.Large },
	"image_art":      func(c Card) string { return c.ImageURIs.ArtCrop },
}

func main() {
	args := os.Args[1:]
	var queryParts []string
	var fieldsFlag string
	var tsvFlag, listFields bool

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-f":
			if i+1 < len(args) {
				fieldsFlag = args[i+1]
				i++
			}
		case "--tsv":
			tsvFlag = true
		case "-list-fields":
			listFields = true
		case "-h", "--help":
			fmt.Fprintf(os.Stderr, "Usage: %s [flags] <scryfall query>\n", os.Args[0])
			fmt.Fprintf(os.Stderr, "\nFlags:\n")
			fmt.Fprintf(os.Stderr, "  -f fields    comma-separated list of fields to display\n")
			fmt.Fprintf(os.Stderr, "  --tsv        output as TSV instead of table\n")
			fmt.Fprintf(os.Stderr, "  -list-fields list all available fields and exit\n")
			os.Exit(0)
		default:
			queryParts = append(queryParts, args[i])
		}
	}

	if listFields {
		printAvailableFields()
		return
	}

	query := strings.Join(queryParts, " ")
	if query == "" {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <scryfall query>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Run with -list-fields to see available fields\n")
		os.Exit(1)
	}

	fields := defaultFields
	if fieldsFlag != "" {
		fields = strings.Split(fieldsFlag, ",")
		for i, f := range fields {
			fields[i] = strings.TrimSpace(f)
		}
	}

	for _, f := range fields {
		if _, ok := allFields[f]; !ok {
			fmt.Fprintf(os.Stderr, "Error: unknown field %q\n", f)
			fmt.Fprintf(os.Stderr, "Run with -list-fields to see available fields\n")
			os.Exit(1)
		}
	}

	client := NewAPIClient()
	cards, err := client.SearchCards(query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(cards) == 0 {
		fmt.Println("No cards found.")
		return
	}

	printCards(cards, fields, tsvFlag)
}

func printAvailableFields() {
	fmt.Println("Available fields:")
	for _, f := range defaultFields {
		fmt.Printf("  %s (default)\n", f)
	}
	for f := range allFields {
		isDefault := false
		for _, d := range defaultFields {
			if d == f {
				isDefault = true
				break
			}
		}
		if !isDefault {
			fmt.Printf("  %s\n", f)
		}
	}
}

func printCards(cards []Card, fields []string, asTSV bool) {
	labels := make([]string, len(fields))
	for i, f := range fields {
		labels[i] = strings.ToUpper(strings.ReplaceAll(f, "_", " "))
	}

	if asTSV {
		fmt.Println(strings.Join(labels, "\t"))
		for _, card := range cards {
			row := make([]string, len(fields))
			for j, field := range fields {
				fn := allFields[field]
				value := fn(card)
				if value == "" {
					value = "-"
				}
				row[j] = strings.ReplaceAll(value, "\n", "\\n")
			}
			fmt.Println(strings.Join(row, "\t"))
		}
		return
	}

	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width < 40 {
		width = 120
	}
	width -= 2

	tbl := tablewriter.NewTable(os.Stdout,
		tablewriter.WithHeader(labels),
		tablewriter.WithRowAutoWrap(1),
		tablewriter.WithMaxWidth(width),
		tablewriter.WithRendition(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		}),
	)

	for _, card := range cards {
		row := make([]string, len(fields))
		for j, field := range fields {
			fn := allFields[field]
			value := fn(card)
			if value == "" {
				value = "-"
			}
			row[j] = value
		}
		tbl.Append(row)
	}

	tbl.Render()
}
