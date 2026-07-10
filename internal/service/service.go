package service

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	if isMorseFormat(input) {
		return morseToTextStrict(input)
	}

	return textToMorseStrict(input)
}

func isMorseFormat(s string) bool {
	hasDotOrDash := false

	for _, r := range s {
		switch r {
		case '.', '-':
			hasDotOrDash = true
		case ' ':
		default:
			return false
		}
	}

	return hasDotOrDash
}

func morseToTextStrict(init string) (string, error) {
	var lastErr error
	handler := func(err error) string {
		if e, ok := err.(morse.ErrNoEncoding); ok {
			lastErr = fmt.Errorf("неизвестный код Морзе: %q", e.Text)
		} else {
			lastErr = err
		}
		return ""
	}

	c := morse.NewConverter(
		morse.DefaultMorse,
		morse.WithCharSeparator(" "),
		morse.WithWordSeparator("   "),
		morse.WithTrailingSeparator(false),
		morse.WithHandler(handler),
	)

	result := c.ToText(init)
	if lastErr != nil {
		return "", lastErr
	}
	if strings.TrimSpace(init) != "" && strings.TrimSpace(result) == "" {
		return "", fmt.Errorf("пустой результат при декодировании Морзе: %q", init)
	}
	return result, nil
}

func textToMorseStrict(text string) (string, error) {
	var lastErr error
	handler := func(err error) string {
		if e, ok := err.(morse.ErrNoEncoding); ok {
			lastErr = fmt.Errorf("невозможно закодировать символ: %q", e.Text)
		} else {
			lastErr = err
		}
		return ""
	}

	c := morse.NewConverter(
		morse.DefaultMorse,
		morse.WithCharSeparator(" "),
		morse.WithWordSeparator("   "),
		morse.WithTrailingSeparator(false),
		morse.WithHandler(handler),
	)

	var resultParts []string
	currentWord := make([]rune, 0)

	for _, ch := range text {
		chUpper := unicode.ToUpper(ch)

		if ch == ' ' || ch == '\t' || ch == '\n' {
			if len(currentWord) > 0 {
				wordStr := string(currentWord)
				wordMorse := c.ToMorse(wordStr)
				resultParts = append(resultParts, wordMorse)
				currentWord = currentWord[:0]
			}

			resultParts = append(resultParts, "   ")
			continue
		}

		currentWord = append(currentWord, chUpper)
	}

	if len(currentWord) > 0 {
		wordStr := string(currentWord)
		wordMorse := c.ToMorse(wordStr)
		resultParts = append(resultParts, wordMorse)
	}

	if lastErr != nil {
		return "", lastErr
	}

	result := strings.Join(resultParts, "")

	if strings.TrimSpace(text) != "" && strings.TrimSpace(result) == "" {
		return "", fmt.Errorf("пустой результат при кодировании текста: %q", text)
	}

	return result, nil
}
