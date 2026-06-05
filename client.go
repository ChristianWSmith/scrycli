package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Card struct {
	Name          string   `json:"name"`
	ManaCost      string   `json:"mana_cost"`
	TypeLine      string   `json:"type_line"`
	Rarity        string   `json:"rarity"`
	OracleText    string   `json:"oracle_text"`
	Power         string   `json:"power"`
	Toughness     string   `json:"toughness"`
	ColorIdentity []string `json:"color_identity"`
	SetName       string   `json:"set_name"`
	ReleasedAt    string   `json:"released_at"`
	Prices        struct {
		USD string `json:"usd"`
		EUR string `json:"eur"`
		TIX string `json:"tix"`
	} `json:"prices"`
	ImageURIs struct {
		Small   string `json:"small"`
		Normal  string `json:"normal"`
		Large   string `json:"large"`
		ArtCrop string `json:"art_crop"`
	} `json:"image_uris"`
}

type SearchResponse struct {
	Data       []Card `json:"data"`
	NextPage   string `json:"next_page"`
	TotalCards int    `json:"total_cards"`
}

type APIClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewAPIClient() *APIClient {
	return &APIClient{
		BaseURL:    "https://api.scryfall.com/cards/search",
		HTTPClient: http.DefaultClient,
	}
}

func (c *APIClient) SearchCards(query string) ([]Card, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("order", "name")
	params.Set("dir", "asc")

	req, err := http.NewRequest("GET", c.BaseURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "scrycli/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Details string `json:"details"`
		}
		json.Unmarshal(body, &errResp)
		if errResp.Details != "" {
			return nil, fmt.Errorf("Scryfall API error: %s", errResp.Details)
		}
		return nil, fmt.Errorf("Scryfall API error: %s", resp.Status)
	}

	var searchResp SearchResponse
	if err := json.Unmarshal(body, &searchResp); err != nil {
		return nil, err
	}

	return searchResp.Data, nil
}
