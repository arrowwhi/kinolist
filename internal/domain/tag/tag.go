// Package tag — личные теги пользователя: произвольные метки поверх его
// коллекции фильмов и сериалов.
package tag

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxPerUser — сколько тегов может завести один пользователь.
	MaxPerUser = 100
	// MaxNameLength — предел длины названия в рунах.
	MaxNameLength = 30
	// DefaultEmoji ставится, если эмодзи не передан или пустой.
	DefaultEmoji = "🏷️"
	// maxEmojiLength в рунах: составные эмодзи (ZWJ-последовательности,
	// флаги, модификаторы тона) занимают несколько рун.
	maxEmojiLength = 16
)

var (
	ErrNotFound      = errors.New("tag not found")
	ErrAlreadyExists = errors.New("tag with this name already exists")
	ErrLimitReached  = errors.New("tag limit reached")
	ErrUnknownTag    = errors.New("unknown tag")
	ErrInvalidName   = errors.New("invalid tag name")
	ErrInvalidEmoji  = errors.New("invalid tag emoji")
	ErrEmptyUpdate   = errors.New("tag update has nothing to change")
)

// Tag — тег пользователя. Счётчики — число записей коллекции с этим тегом
// по статусам; фильмы и сериалы считаются вместе.
type Tag struct {
	ID               int64
	UserID           int64
	Name             string
	Emoji            string
	IsFavorite       bool
	WantToWatchCount int
	WatchedCount     int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Update — частичное изменение тега; nil-поля не трогаются.
type Update struct {
	Name       *string
	Emoji      *string
	IsFavorite *bool
}

// Empty сообщает, что изменение ничего не меняет.
func (u Update) Empty() bool {
	return u.Name == nil && u.Emoji == nil && u.IsFavorite == nil
}

// Normalize проверяет переданные поля и приводит их к сохраняемому виду.
func (u Update) Normalize() (Update, error) {
	if u.Empty() {
		return u, ErrEmptyUpdate
	}
	if u.Name != nil {
		name, err := NormalizeName(*u.Name)
		if err != nil {
			return u, err
		}
		u.Name = &name
	}
	if u.Emoji != nil {
		emoji, err := NormalizeEmoji(*u.Emoji)
		if err != nil {
			return u, err
		}
		u.Emoji = &emoji
	}
	return u, nil
}

// NormalizeName обрезает пробелы по краям и проверяет название: 1..30 рун,
// без управляющих символов и хотя бы один видимый символ (имя из одних
// невидимых символов вроде ZWSP не проходит).
func NormalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n == 0 || n > MaxNameLength || !utf8.ValidString(name) {
		return "", ErrInvalidName
	}
	visible := false
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", ErrInvalidName
		}
		if unicode.IsGraphic(r) && !unicode.IsSpace(r) {
			visible = true
		}
	}
	if !visible {
		return "", ErrInvalidName
	}
	return name, nil
}

// NameKey — ключ уникальности названия без учёта регистра.
func NameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// NormalizeEmoji проверяет, что строка похожа на один эмодзи: короткая и без
// букв, цифр, пробелов и управляющих символов. Пустая строка заменяется на
// DefaultEmoji.
func NormalizeEmoji(emoji string) (string, error) {
	emoji = strings.TrimSpace(emoji)
	if emoji == "" {
		return DefaultEmoji, nil
	}
	if !utf8.ValidString(emoji) || utf8.RuneCountInString(emoji) > maxEmojiLength {
		return "", ErrInvalidEmoji
	}
	for _, r := range emoji {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", ErrInvalidEmoji
		}
	}
	return emoji, nil
}
