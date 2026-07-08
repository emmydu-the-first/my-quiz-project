package asciiart

import (
	"fmt"
	"os"
	"strings"
)

var banner = map[rune][]string{}

const cHeight = 8

func LoadBanner(file string) (map[rune][]string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("error reading file, %w", err)
	}

	content := string(data)
	lines := strings.Split(content, "\n")

	if len(lines) == 0 {
		return nil, fmt.Errorf("empty banner file, %w", err)
	}

	if len(lines) != 856 {
		return nil, fmt.Errorf("invalid banner file, %w", err)
	}

	cC := 32
	for start := 1; start <= len(lines)-cHeight; start += cHeight + 1 {
		banner[rune(cC)] = lines[start : start+cHeight]
		cC++
	}

	return banner, nil
}















































































	// data, err := os.ReadFile(file)
	// if err != nil {
	// 	return nil, err
	// }

	// if len(data) == 0 {
	// 	return nil, errors.New("empty file")
	// }
	// content := strings.ReplaceAll(string(data), "\r\n", "\n")

	// lines := strings.Split(content, "\n")
	// start := 1

	// if len(lines) != 856 {
	// 	return nil, errors.New("invalid content")
	// }

	// result := make(map[rune][]string)

	// for char := ' '; char <= '~'; char++ {
	// 	art := lines[start : start+8]

	// 	result[rune(char)] = art
	// 	start += 9
	// }
	// return result, nil

	// func LoadBanner(file string) (map[rune][]string, error) {
	// data, err := os.Open(file)
	// if err != nil {
	// 	return nil, err
	// }
	// defer data.Close()

	// scanner := bufio.NewScanner(data)

	// // Skip first empty line
	// if !scanner.Scan() {
	// 	return nil, errors.New("empty file")
	// }

	// result := make(map[rune][]string, 95)

	// char := ' '

	// for char <= '~' {
	// 	block := make([]string, 0, 8)

	// 	for i := 0; i < 8; i++ {
	// 		if !scanner.Scan() {
	// 			return nil, errors.New("invalid banner format")
	// 		}
	// 		block = append(block, scanner.Text())
	// 	}

	// 	result[char] = block
	// 	char++

	// 	// Skip separator line
	// 	if scanner.Scan() {
	// 		_ = scanner.Text()
	// 	}
	// }

	// if err := scanner.Err(); err != nil {
	// 	return nil, err
	// }

	// if len(result) != 95 {
	// 	return nil, errors.New("invalid banner file")
	// }

	// return result, nil

