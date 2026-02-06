package enum

import (
	"reservation/pkg/errors"
)

type Language string

const (
	LanguageEnglish Language = "en"
	LanguageIndonesian Language = "id"
)

var validLanguages = map[Language]bool{
	LanguageEnglish:    true,
	LanguageIndonesian: true,
}

func NewLanguage(lang string) (Language, error) {
	l := Language(lang)

	if !validLanguages[l] {
		return "", errors.ValidationFailed.Msg("unsupported language")
	}

	return l, nil
}

func (l Language) String() string {
	return string(l)
}

func (l Language) IsValid() bool {
	return validLanguages[l]
}

func (l Language) Equals(other Language) bool {
	return l == other
}
