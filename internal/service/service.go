package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func MorseRevert(input string) (string, error) {
	//Проверка на пустую строку
	if input == "" {
		return "", errors.New("empty line was entered")
	}

	//Проверка на строку из пробелов
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("string contains only spaces")
	}

	//Определение, является ли строка азбукой Морзе
	var isMorse = true

	for _, r := range trimmed {
		if r == ' ' {
			continue
		}
		if r != '.' && r != '-' {
			isMorse = false
			break
		}
	}

	//Перевод текста в азбуку Мозрзе
	if !isMorse {
		return morse.ToMorse(input), nil
	}
	//Перевод азбуки Морзе в текст
	return morse.ToText(input), nil
}
