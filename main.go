package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	err := processFile("sample.txt", "result.txt")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("File processed successfully!")
	}
}

func processFile(input, output string) error {
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}

	text := string(data)

	text = convertHex(text)
	text = convertBin(text)
	text = applyCaseCommands(text)
	text = formatPunctuation(text)
	text = formatQuotes(text)
	text = fixArticles(text)

	return os.WriteFile(output, []byte(text), 0644)
}

//////////////////// HEX ////////////////////

func convertHex(text string) string {
	// Only match numbers followed by (hex)
	re := regexp.MustCompile(`\b([0-9A-Fa-f]+)\s*\(hex\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := regexp.MustCompile(`([0-9A-Fa-f]+)`).FindStringSubmatch(match)
		val, _ := strconv.ParseInt(parts[1], 16, 64)
		return fmt.Sprintf("%d", val)
	})
}

//////////////////// BIN ////////////////////

func convertBin(text string) string {
	// Only match numbers followed by (bin)
	re := regexp.MustCompile(`\b([01]+)\s*\(bin\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := regexp.MustCompile(`([01]+)`).FindStringSubmatch(match)
		val, _ := strconv.ParseInt(parts[1], 2, 64)
		return fmt.Sprintf("%d", val)
	})
}

//////////////////// CASE COMMANDS ////////////////////

func applyCaseCommands(text string) string {
	re := regexp.MustCompile(`\((up|low|cap)(?:,\s*(\d+))?\)`)
	words := strings.Fields(text)

	for {
		loc := re.FindStringSubmatchIndex(strings.Join(words, " "))
		if loc == nil {
			break
		}

		full := re.FindStringSubmatch(strings.Join(words, " "))
		cmd := full[1]
		count := 1
		if full[2] != "" {
			n, _ := strconv.Atoi(full[2])
			count = n
		}

		// Find index of command
		fullText := strings.Join(words, " ")
		index := strings.Index(fullText, full[0])
		wordIndex := len(strings.Fields(fullText[:index]))

		// Apply transformation
		for i := 0; i < count && wordIndex-1-i >= 0; i++ {
			switch cmd {
			case "up":
				words[wordIndex-1-i] = strings.ToUpper(words[wordIndex-1-i])
			case "low":
				words[wordIndex-1-i] = strings.ToLower(words[wordIndex-1-i])
			case "cap":
				w := strings.ToLower(words[wordIndex-1-i])
				words[wordIndex-1-i] = strings.ToUpper(string(w[0])) + w[1:]
			}
		}

		// Remove command
		words = append(words[:wordIndex], words[wordIndex+len(strings.Fields(full[0])):]...)
	}

	return strings.Join(words, " ")
}

//////////////////// PUNCTUATION ////////////////////

func formatPunctuation(text string) string {
	// Remove space before punctuation
	re := regexp.MustCompile(`\s+([.,!?:;]+)`)
	text = re.ReplaceAllString(text, "$1")

	// Ensure space after punctuation (except grouped like ... or !!)
	re2 := regexp.MustCompile(`([.,!?:;]+)([^\s])`)
	text = re2.ReplaceAllString(text, "$1 $2")

	return text
}

//////////////////// QUOTES ////////////////////

func formatQuotes(text string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	return re.ReplaceAllString(text, "'$1'")
}

//////////////////// A → AN ////////////////////

func fixArticles(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		if strings.ToLower(words[i]) == "a" {
			first := unicode.ToLower(rune(words[i+1][0]))
			if strings.ContainsRune("aeiouh", first) {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}

	return strings.Join(words, " ")
}
