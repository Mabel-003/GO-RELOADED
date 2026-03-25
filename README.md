# Go Reloaded

A Go text manipulation tool that applies various transformations to input text files. The program processes text through multiple filters to handle articles, case sensitivity, punctuation, and number conversions.

## Features

- **Article Correction**: Automatically converts between "a" and "an" based on the following word
- **Case Sensitivity**: Transform text case with `(up)`, `(low)`, and `(cap)` markers, with optional repetition counts like `(up, n)`
- **Punctuation Formatting**: Removes spaces before punctuation and adds spaces after punctuation marks
- **Hex & Binary Conversion**: Converts hexadecimal `(hex)` and binary `(bin)` values to decimal

## Installation

```bash
cd /home/gamp/Documents/go-reloaded
go build
```

## Usage

Run the program with input and output file arguments:

```bash
go run main.go sample.txt result.txt
```

Or after building:

```bash
./go-reloaded sample.txt result.txt
```

This reads `sample.txt`, applies all transformations, and writes the result to `result.txt`.

## Example

**Input:**
```
I am exactly how they describe me: ' awesome '
```

**Output:**
```
I am exactly how they describe me: 'awesome'
```

## Text Transformation Markers

### Case Transformations
- `(up)` - Convert previous word to UPPERCASE
- `(low)` - Convert previous word to lowercase
- `(cap)` - Capitalize previous word

- `(up, n)` - Convert previous n words to UPPERCASE
- `(low, n)` - Convert previous n words to lowercase
- `(cap, n)` - Capitalize previous n words

### Number Conversions
- `(hex)` - Convert previous word from hexadecimal to decimal
- `(bin)` - Convert previous word from binary to decimal

### Quotes
- Text within single quotes preserves spaces and punctuation

## Project Structure

```
go-reloaded/
├── main.go                    # Entry point
├── go.mod                     # Go module definition
├── sample.txt                 # Example input file
├── result.txt                 # Generated output file
├── README.txt                 # This file
└── tree/
    ├── article.go             # Article correction logic
    ├── casesensitive.go       # Case transformation logic
    ├── forpunc.go             # Punctuation formatting logic
    └── handlehexandbin.go     # Hex/binary conversion logic
└── testfiles/
    ├── article_test.go        # Article tests
    ├── casesensitive_test.go  # Case sensitivity tests
    ├── forpunc_test.go        # Punctuation tests
    └── hexandbin_test.go      # Hex/binary conversion tests
```

## Testing

Run all tests:

```bash
go test ./testfiles
```

Run a specific test:

```bash
go test -run TestArticle ./testfiles
go test -run TestCaseSensitive ./testfiles
go test -run TestForPunc ./testfiles
go test -run TestHandleHexAndBin ./testfiles
```

## License

Created for educational purposes.