package tag_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/arrowwhi/kinolist/internal/domain/tag"
)

func TestNormalizeName(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
		err  error
	}{
		{name: "кириллица с пробелами", in: "  Новогоднее  ", want: "Новогоднее"},
		{name: "ровно 30 рун", in: strings.Repeat("я", 30), want: strings.Repeat("я", 30)},
		{name: "31 руна", in: strings.Repeat("я", 31), err: tag.ErrInvalidName},
		{name: "пустое", in: "", err: tag.ErrInvalidName},
		{name: "только пробелы", in: "   ", err: tag.ErrInvalidName},
		{name: "эмодзи в названии", in: "Кино 🎬", want: "Кино 🎬"},
		{name: "перевод строки внутри", in: "a\nb", err: tag.ErrInvalidName},
		{name: "табуляция внутри", in: "a\tb", err: tag.ErrInvalidName},
		{name: "управляющий символ", in: "a\x07b", err: tag.ErrInvalidName},
		{name: "только ZWSP", in: "\u200b", err: tag.ErrInvalidName},
		{name: "ZWSP и ZWJ", in: "\u200b\u200d", err: tag.ErrInvalidName},
		{name: "ZWJ внутри видимого", in: "a\u200db", want: "a\u200db"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tag.NormalizeName(tc.in)
			if !errors.Is(err, tc.err) {
				t.Fatalf("err = %v, want %v", err, tc.err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNameKeyIgnoresCase(t *testing.T) {
	if tag.NameKey(" НовоГоднее ") != tag.NameKey("новогоднее") {
		t.Fatal("ключи различаются")
	}
	if tag.NameKey("Ёлка") != "ёлка" {
		t.Fatalf("got %q", tag.NameKey("Ёлка"))
	}
}

func TestNormalizeEmoji(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
		err  error
	}{
		{name: "простой", in: "🎄", want: "🎄"},
		{name: "с пробелами по краям", in: " 🎄 ", want: "🎄"},
		{name: "пустой", in: "", want: tag.DefaultEmoji},
		{name: "пробелы", in: "  ", want: tag.DefaultEmoji},
		{name: "ZWJ-последовательность", in: "👨‍👩‍👧‍👦", want: "👨‍👩‍👧‍👦"},
		{name: "variation selector", in: "❤️", want: "❤️"},
		{name: "флаг", in: "🇷🇺", want: "🇷🇺"},
		{name: "тон кожи", in: "👍🏽", want: "👍🏽"},
		{name: "дефолтный", in: tag.DefaultEmoji, want: tag.DefaultEmoji},
		{name: "буква", in: "a", err: tag.ErrInvalidEmoji},
		{name: "кириллица", in: "ё", err: tag.ErrInvalidEmoji},
		{name: "цифра", in: "7", err: tag.ErrInvalidEmoji},
		{name: "пробел внутри", in: "🎄 🎄", err: tag.ErrInvalidEmoji},
		{name: "эмодзи с буквой", in: "🎄x", err: tag.ErrInvalidEmoji},
		{name: "управляющий", in: "🎄\x07", err: tag.ErrInvalidEmoji},
		{name: "слишком длинный", in: strings.Repeat("🎄", 17), err: tag.ErrInvalidEmoji},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tag.NormalizeEmoji(tc.in)
			if !errors.Is(err, tc.err) {
				t.Fatalf("err = %v, want %v", err, tc.err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUpdateNormalize(t *testing.T) {
	if _, err := (tag.Update{}).Normalize(); !errors.Is(err, tag.ErrEmptyUpdate) {
		t.Fatalf("empty: %v", err)
	}
	name, emoji := "  Летнее ", ""
	got, err := tag.Update{Name: &name, Emoji: &emoji}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if *got.Name != "Летнее" || *got.Emoji != tag.DefaultEmoji {
		t.Fatalf("got %q %q", *got.Name, *got.Emoji)
	}
	bad := "x"
	if _, err := (tag.Update{Emoji: &bad}).Normalize(); !errors.Is(err, tag.ErrInvalidEmoji) {
		t.Fatalf("emoji: %v", err)
	}
	empty := " "
	if _, err := (tag.Update{Name: &empty}).Normalize(); !errors.Is(err, tag.ErrInvalidName) {
		t.Fatalf("name: %v", err)
	}
	fav := false
	if _, err := (tag.Update{IsFavorite: &fav}).Normalize(); err != nil {
		t.Fatalf("favorite: %v", err)
	}
}
