# scrycli

A command-line tool for searching Magic: The Gathering cards using the [Scryfall API](https://scryfall.com/docs/api).

> **Disclaimer:** This is an unofficial, community-made tool. It is **not** endorsed by, affiliated with, or supported by Scryfall. Use at your own discretion.

## Installation

```bash
go build -o scrycli .
```

Or install directly:

```bash
go install ./...
```

## Usage

```
scrycli [flags] <scryfall query>
```

### Basic Search

Search using [Scryfall's query syntax](https://scryfall.com/docs/syntax):

```bash
# Search for green creatures with CMC <= 2
scrycli "t:creature cmc<=2 c:g"

# Search for a specific card
scrycli "birds of paradise"

# Search for all dragons
scrycli "t:dragon"
```

### Output Format

By default, results are displayed in a formatted table that respects your terminal width:

```
┌───────────────────┬───────────┬─────────────────┬───────┬───────────┐
│       NAME        │ MANA COST │    TYPE LINE    │ POWER │ TOUGHNESS │
├───────────────────┼───────────┼─────────────────┼───────┼───────────┤
│ Birds of Paradise │ {G}       │ Creature — Bird │ 0     │ 1         │
└───────────────────┴───────────┴─────────────────┴───────┴───────────┘
```

Use `--tsv` for TSV output (useful for piping to other tools). Newlines in fields are escaped to literal `\n` to preserve line structure without breaking TSV formatting:

```bash
scrycli --tsv "t:creature cmc<=2 c:g"
```

```
NAME	MANA COST	TYPE LINE	POWER	TOUGHNESS
Aberrant	{X}{1}{G}	Creature — Tyranid Mutant	0	0
Bear Cub	{1}{G}	Creature — Bear	2	2
...
```

### Selecting Fields

Use `-f` to specify which fields to display (comma-separated):

```bash
scrycli -f "name,oracle_text,price_usd" "birds of paradise"
```

### Default Fields

- `name`
- `mana_cost`
- `type_line`
- `power`
- `toughness`

### Available Fields

Run `scrycli -list-fields` to see all available fields:

| Field            | Description                    |
|------------------|--------------------------------|
| `name`           | Card name                      |
| `mana_cost`      | Mana cost                      |
| `type_line`      | Type line                      |
| `power`          | Power                          |
| `toughness`      | Toughness                      |
| `rarity`         | Card rarity                    |
| `oracle_text`    | Rules text                     |
| `color_identity` | Color identity                 |
| `set_name`       | Set name                       |
| `released_at`    | Release date                   |
| `price_usd`      | USD price                      |
| `price_eur`      | EUR price                      |
| `price_tix`      | MTGO price (TIX)               |
| `image_small`    | Small card image URL           |
| `image_normal`   | Normal card image URL          |
| `image_large`    | Large card image URL           |
| `image_art`      | Art crop image URL             |

### Flags

| Flag           | Description                              |
|----------------|------------------------------------------|
| `-f`           | Comma-separated list of fields to show   |
| `--tsv`        | Output as TSV instead of table           |
| `-list-fields` | List all available fields and exit       |
| `-h`           | Show help                                |

## Examples

```bash
# Get card names and prices for a commander deck search
scrycli -f "name,price_usd" "t:legendary c:w c:u"

# Export all green 1-drops to TSV
scrycli --tsv -f "name,mana_cost,type_line,power,toughness,oracle_text" "cmc=1 c:g" > greendrops.tsv

# Find all cards with a specific keyword
scrycli "keyword:flying t:creature"

# Search by artist
scrycli "artist:\"seb mckinnon\" t:creature"
```

## Query Syntax

Scrycli passes your query directly to Scryfall's API. See the [Scryfall syntax documentation](https://scryfall.com/docs/syntax) for the full list of supported query operators.

## License

MIT
