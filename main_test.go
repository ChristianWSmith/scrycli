package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const mockBirdsResponse = `{
	"object": "list",
	"total_cards": 1,
	"has_more": false,
	"data": [
		{
			"object": "card",
			"name": "Birds of Paradise",
			"mana_cost": "{G}",
			"type_line": "Creature — Bird",
			"oracle_text": "Flying\n{T}: Add one mana of any color.",
			"power": "0",
			"toughness": "1",
			"rarity": "rare",
			"color_identity": ["G"],
			"set_name": "Ravnica Remastered",
			"released_at": "2024-01-12",
			"prices": {
				"usd": "15.51",
				"eur": "14.20",
				"tix": "3.50"
			},
			"image_uris": {
				"small": "https://cards.scryfall.io/small/front/3/d/test.jpg",
				"normal": "https://cards.scryfall.io/normal/front/3/d/test.jpg",
				"large": "https://cards.scryfall.io/large/front/3/d/test.jpg",
				"art_crop": "https://cards.scryfall.io/art_crop/front/3/d/test.jpg"
			}
		}
	]
}`

const mockCreaturesResponse = `{
	"object": "list",
	"total_cards": 2,
	"has_more": false,
	"data": [
		{
			"object": "card",
			"name": "Bear Cub",
			"mana_cost": "{1}{G}",
			"type_line": "Creature — Bear",
			"oracle_text": "",
			"power": "2",
			"toughness": "2",
			"rarity": "common",
			"color_identity": ["G"],
			"set_name": "Core Set 2021",
			"released_at": "2020-07-17",
			"prices": {"usd": "0.10", "eur": "0.05", "tix": ""},
			"image_uris": {"small": "", "normal": "", "large": "", "art_crop": ""}
		},
		{
			"object": "card",
			"name": "Grizzly Bears",
			"mana_cost": "{1}{G}",
			"type_line": "Creature — Bear",
			"oracle_text": "",
			"power": "2",
			"toughness": "2",
			"rarity": "common",
			"color_identity": ["G"],
			"set_name": "Core Set 2021",
			"released_at": "2020-07-17",
			"prices": {"usd": "0.12", "eur": "0.08", "tix": ""},
			"image_uris": {"small": "", "normal": "", "large": "", "art_crop": ""}
		}
	]
}`

const mockEmptyResponse = `{
	"object": "list",
	"total_cards": 0,
	"has_more": false,
	"data": []
}`

const mockErrorResponse = `{
	"object": "error",
	"details": "Invalid query syntax"
}`

func newMockServer(response string, statusCode int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write([]byte(response))
	}))
}

func TestSearchCards(t *testing.T) {
	server := newMockServer(mockBirdsResponse, http.StatusOK)
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	cards, err := client.SearchCards("birds of paradise")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(cards))
	}

	card := cards[0]
	if card.Name != "Birds of Paradise" {
		t.Errorf("expected name 'Birds of Paradise', got %q", card.Name)
	}
	if card.ManaCost != "{G}" {
		t.Errorf("expected mana cost '{G}', got %q", card.ManaCost)
	}
	if card.TypeLine != "Creature — Bird" {
		t.Errorf("expected type line 'Creature — Bird', got %q", card.TypeLine)
	}
	if card.Power != "0" {
		t.Errorf("expected power '0', got %q", card.Power)
	}
	if card.Toughness != "1" {
		t.Errorf("expected toughness '1', got %q", card.Toughness)
	}
	if card.OracleText != "Flying\n{T}: Add one mana of any color." {
		t.Errorf("unexpected oracle text: %q", card.OracleText)
	}
}

func TestSearchCardsMultiple(t *testing.T) {
	server := newMockServer(mockCreaturesResponse, http.StatusOK)
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	cards, err := client.SearchCards("t:creature cmc<=2 c:g")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(cards) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(cards))
	}

	if cards[0].Name != "Bear Cub" {
		t.Errorf("expected first card 'Bear Cub', got %q", cards[0].Name)
	}
	if cards[1].Name != "Grizzly Bears" {
		t.Errorf("expected second card 'Grizzly Bears', got %q", cards[1].Name)
	}
}

func TestSearchCardsEmpty(t *testing.T) {
	server := newMockServer(mockEmptyResponse, http.StatusOK)
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	cards, err := client.SearchCards("nonexistent card xyz123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(cards) != 0 {
		t.Fatalf("expected 0 cards, got %d", len(cards))
	}
}

func TestSearchCardsError(t *testing.T) {
	server := newMockServer(mockErrorResponse, http.StatusBadRequest)
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	_, err := client.SearchCards("invalid query")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "Invalid query syntax") {
		t.Errorf("expected error to contain 'Invalid query syntax', got %v", err)
	}
}

func TestAllFieldsExtractor(t *testing.T) {
	card := Card{
		Name:          "Test Card",
		ManaCost:      "{2}{G}",
		TypeLine:      "Creature — Elf",
		Rarity:        "rare",
		OracleText:    "Test ability",
		Power:         "3",
		Toughness:     "4",
		ColorIdentity: []string{"G", "W"},
		SetName:       "Test Set",
		ReleasedAt:    "2024-01-01",
	}
	card.Prices.USD = "10.00"
	card.Prices.EUR = "9.50"
	card.Prices.TIX = "2.00"
	card.ImageURIs.Small = "small_url"
	card.ImageURIs.Normal = "normal_url"
	card.ImageURIs.Large = "large_url"
	card.ImageURIs.ArtCrop = "art_url"

	tests := []struct {
		field    string
		expected string
	}{
		{"name", "Test Card"},
		{"mana_cost", "{2}{G}"},
		{"type_line", "Creature — Elf"},
		{"rarity", "rare"},
		{"oracle_text", "Test ability"},
		{"power", "3"},
		{"toughness", "4"},
		{"color_identity", "G, W"},
		{"set_name", "Test Set"},
		{"released_at", "2024-01-01"},
		{"price_usd", "10.00"},
		{"price_eur", "9.50"},
		{"price_tix", "2.00"},
		{"image_small", "small_url"},
		{"image_normal", "normal_url"},
		{"image_large", "large_url"},
		{"image_art", "art_url"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			fn, ok := allFields[tt.field]
			if !ok {
				t.Fatalf("field %q not found in allFields", tt.field)
			}
			got := fn(card)
			if got != tt.expected {
				t.Errorf("field %q: expected %q, got %q", tt.field, tt.expected, got)
			}
		})
	}
}

func TestDefaultFields(t *testing.T) {
	expected := []string{"name", "mana_cost", "type_line", "power", "toughness"}
	if len(defaultFields) != len(expected) {
		t.Fatalf("expected %d default fields, got %d", len(expected), len(defaultFields))
	}
	for i, f := range expected {
		if defaultFields[i] != f {
			t.Errorf("default field %d: expected %q, got %q", i, f, defaultFields[i])
		}
	}
}

func TestPrintCardsTSV(t *testing.T) {
	server := newMockServer(mockCreaturesResponse, http.StatusOK)
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	cards, err := client.SearchCards("t:creature")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fields := []string{"name", "mana_cost", "power", "toughness"}

	var buf bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printCards(cards, fields, true)

	w.Close()
	os.Stdout = oldStdout
	buf.ReadFrom(r)

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")

	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (header + 2 cards), got %d", len(lines))
	}

	if lines[0] != "NAME\tMANA COST\tPOWER\tTOUGHNESS" {
		t.Errorf("unexpected header: %q", lines[0])
	}

	if !strings.Contains(lines[1], "Bear Cub") {
		t.Errorf("expected first card to contain 'Bear Cub', got %q", lines[1])
	}

	if !strings.Contains(lines[2], "Grizzly Bears") {
		t.Errorf("expected second card to contain 'Grizzly Bears', got %q", lines[2])
	}
}

func TestPrintCardsTSVWithMultiline(t *testing.T) {
	server := newMockServer(mockBirdsResponse, http.StatusOK)
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	cards, err := client.SearchCards("birds")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fields := []string{"name", "oracle_text"}

	var buf bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printCards(cards, fields, true)

	w.Close()
	os.Stdout = oldStdout
	buf.ReadFrom(r)

	output := buf.String()

	if !strings.Contains(output, "Birds of Paradise") {
		t.Errorf("expected output to contain 'Birds of Paradise', got %q", output)
	}

	if !strings.Contains(output, "Flying\\n{T}") {
		t.Errorf("expected output to contain literal '\\n' in oracle text, got %q", output)
	}

	if strings.Contains(output, "\n") && strings.Count(output, "\n") > 2 {
		t.Errorf("expected only header and one data line (no real newlines in data), got %q", output)
	}
}

func TestPrintCardsTable(t *testing.T) {
	server := newMockServer(mockCreaturesResponse, http.StatusOK)
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	cards, err := client.SearchCards("t:creature")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fields := []string{"name", "power", "toughness"}

	var buf bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printCards(cards, fields, false)

	w.Close()
	os.Stdout = oldStdout
	buf.ReadFrom(r)

	output := buf.String()

	if !strings.Contains(output, "NAME") {
		t.Error("expected table to contain header 'NAME'")
	}
	if !strings.Contains(output, "Bear Cub") {
		t.Error("expected table to contain 'Bear Cub'")
	}
	if !strings.Contains(output, "Grizzly Bears") {
		t.Error("expected table to contain 'Grizzly Bears'")
	}
	if !strings.Contains(output, "│") {
		t.Error("expected table to have column separators")
	}
	if !strings.Contains(output, "─") {
		t.Error("expected table to have horizontal lines")
	}
}

func TestPrintCardsEmptyFields(t *testing.T) {
	card := Card{
		Name:     "Test Card",
		ManaCost: "{1}",
		TypeLine: "Creature — Test",
	}

	fields := []string{"name", "power", "toughness"}

	var buf bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printCards([]Card{card}, fields, true)

	w.Close()
	os.Stdout = oldStdout
	buf.ReadFrom(r)

	output := buf.String()

	if !strings.Contains(output, "-") {
		t.Errorf("expected empty fields to show as '-', got %q", output)
	}
}

func TestPrintAvailableFields(t *testing.T) {
	var buf bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printAvailableFields()

	w.Close()
	os.Stdout = oldStdout
	buf.ReadFrom(r)

	output := buf.String()

	if !strings.Contains(output, "Available fields:") {
		t.Error("expected output to contain 'Available fields:'")
	}
	if !strings.Contains(output, "(default)") {
		t.Error("expected output to mark default fields")
	}
	for _, f := range defaultFields {
		if !strings.Contains(output, f) {
			t.Errorf("expected output to contain default field %q", f)
		}
	}
}

func TestAPIClientRequestHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		accept := r.Header.Get("Accept")

		if ua != "scrycli/1.0" {
			t.Errorf("expected User-Agent 'scrycli/1.0', got %q", ua)
		}
		if accept != "application/json" {
			t.Errorf("expected Accept 'application/json', got %q", accept)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(SearchResponse{Data: []Card{}})
	}))
	defer server.Close()

	client := &APIClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	_, err := client.SearchCards("test")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
