package main

import (
	"regexp"
	"strconv"
	"strings"
)

func tokenize(text string) []string {

	s := regexp.MustCompile(`\([^)]+\)|\S+`)
	return s.FindAllString(text, -1)
}

func ProcessHexAndBin(words []string) []string {
	var result []string
	for _, w := range words {
		if w == "(hex)" {
			if len(result) > 0 {
				val, err := strconv.ParseInt(result[len(result)-1], 16, 64)
				if err == nil {
					result[len(result)-1] = strconv.FormatInt(val, 10)
				}
			}
			continue
		}
		if w == "(bin)" {
			if len(result) > 0 {
				val, err := strconv.ParseInt(result[len(result)-1], 2, 64)
				if err == nil {
					result[len(result)-1] = strconv.FormatInt(val, 10)
				}
			}
			continue
		}
		result = append(result, w)
	}
	return result
}

func ProcessModifiers(tokens []string) []string {
	re := regexp.MustCompile(`\((\w+)(?:,\s*(\d+))?\)`)
	var res []string

	for _, t := range tokens {
		if matches := re.FindStringSubmatch(t); len(matches) > 0 {
			mode := matches[1]
			count := 1
			if matches[2] != "" {
				if n, err := strconv.Atoi(matches[2]); err == nil {
					count = n
				}
			}

			for i := 0; i < count && i < len(res); i++ {
				idx := len(res) - 1 - i
				switch mode {
				case "up":
					res[idx] = strings.ToUpper(res[idx])
				case "low":
					res[idx] = strings.ToLower(res[idx])
				case "cap":
					if s := res[idx]; len(s) > 0 {
						res[idx] = strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
					}
				}
			}
			continue
		}

		res = append(res, t)
	}

	return res
}

func punctuation(text string) string {

	text = regexp.MustCompile(`\s+([,.:;?!])`).ReplaceAllString(text, `$1`)

	text = regexp.MustCompile(`'\s+(.*?)\s+'`).ReplaceAllString(text, `'$1'`)

	return text
}

func Article(text string) string {
	text = regexp.MustCompile(`\bA\s+([AEIOUaeiou])`).ReplaceAllString(text, `An $1`)

	text = regexp.MustCompile(`\ba\s+([AEIOUaeiou])`).ReplaceAllString(text, `an $1`)

	return text
}

func Quote(text string) string {

	text = regexp.MustCompile(`"\s*(.*?)\s*"`).ReplaceAllString(text, `"$1"`)
	text = regexp.MustCompile(`'\s*(.*?)\s*'`).ReplaceAllString(text, `'$1'`)
	text = regexp.MustCompile(`(['"])\s*([,.!?:;])`).ReplaceAllString(text, `$1$2`)

	return text
}

func Processed(text string) string {
	tokens := tokenize(text)
	tokens = ProcessHexAndBin(tokens)
	tokens = ProcessModifiers(tokens)

	result := strings.Join(tokens, " ")
	result = punctuation(result)
	result = Article(result)
	result = Quote(result)
	return result
}
