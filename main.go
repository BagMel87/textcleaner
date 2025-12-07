package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"

	utfenc "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func main() {
	// Define command-line flags
	inputFile := flag.String("input", "", "Input file path (required)")
	outputFile := flag.String("output", "", "Output file path (required)")
	stripPunct := flag.Bool("strip-punct", false, "Strip punctuation from text")
	noEmpty := flag.Bool("no-empty", false, "Remove empty lines")

	flag.Parse()

	// Validate required flags
	if *inputFile == "" || *outputFile == "" {
		fmt.Println("Error: Both --input and --output flags are required")
		flag.Usage()
		os.Exit(1)
	}

	// Read input file
	content, err := readFile(*inputFile)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Clean the text
	cleaned := cleanText(content, *stripPunct, *noEmpty)

	// Write to output file
	err = writeFile(*outputFile, cleaned)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Successfully cleaned text from '%s' to '%s'\n", *inputFile, *outputFile)
}

// readFile reads the content of a file and returns it as a string
func readFile(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// writeFile writes content to a file
func writeFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

// cleanText applies all cleaning operations to the text
func cleanText(text string, stripPunct bool, noEmpty bool) string {
	// 1. Normalize UTF-8
	text = normalizeUTF8(text)

	// 2. Remove extra spaces
	text = removeExtraSpaces(text)

	// 3. Strip punctuation if flag is set
	if stripPunct {
		text = stripPunctuation(text)
	}

	// 4. Remove empty lines if flag is set
	if noEmpty {
		text = removeEmptyLines(text)
	}

	return text
}

// normalizeUTF8 ensures the text is valid UTF-8
func normalizeUTF8(text string) string {
	// Create a transformer that converts to UTF-8
	decoder := utfenc.UTF8.NewDecoder()
	encoder := utfenc.UTF8.NewEncoder()

	// Transform the text
	result, _, err := transform.String(transform.Chain(decoder, encoder), text)
	if err != nil {
		// If transformation fails, manually clean invalid UTF-8
		return strings.ToValidUTF8(text, "")
	}

	return result
}

// removeExtraSpaces removes multiple consecutive spaces and normalizes whitespace
func removeExtraSpaces(text string) string {
	// Replace multiple spaces with single space
	spaceRegex := regexp.MustCompile(`[ \t]+`)
	text = spaceRegex.ReplaceAllString(text, " ")

	// Trim spaces at the beginning and end of each line
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}

	return strings.Join(lines, "\n")
}

// stripPunctuation removes all punctuation characters from the text
func stripPunctuation(text string) string {
	var result strings.Builder
	for _, r := range text {
		if !unicode.IsPunct(r) {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// removeEmptyLines removes all empty lines from the text
func removeEmptyLines(text string) string {
	var result []string
	scanner := bufio.NewScanner(strings.NewReader(text))

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) != "" {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}
