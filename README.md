# pmetrics-cli

A small Go tool that reads a folder of prompt files and prints length and
repetition numbers for each one. I built it while learning Go, so the code
sticks to the standard library and stays readable.

## Quick start

```sh
git clone https://github.com/dw0799/pmetrics-cli
cd pmetrics-cli
go run . testdata/prompts --top 3
```

```text
PROMPT              WORDS  UNIQUE  REPEAT
nginx-access.txt       42   0.810   0.071
nginx-errors.txt       18   0.889   0.000

TOP PHRASES
  3  upstream timed out
  2  status code
```

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `--top N` | `5` | how many repeated two-word phrases to print; `0` hides the list |
| `--min-words N` | `0` | skip prompts with fewer words than this |
| `--json` | `false` | print the whole report as JSON instead of a table |

The positional argument is the directory to read. Every regular file in it is
treated as one prompt, so `.txt` and `.md` files both work. Files are sorted by
name, and hidden files are ignored.

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | report printed |
| `1` | bad flag, unreadable directory, or negative `--top` |

## How the numbers work

- `WORDS` counts tokens after lowercasing and splitting on anything that is not
  a letter or digit.
- `UNIQUE` is unique words divided by total words.
- `REPEAT` is the share of words that sit in a repeated two-word phrase, so a
  prompt that loops the same sentence scores close to 1.

## Tests

```sh
go test ./...
go vet ./...
```

## Notes

`--top 0` is useful when you only want the per-prompt table. Very large
directories are read one file at a time, so memory grows with the whole
collection rather than per file.
