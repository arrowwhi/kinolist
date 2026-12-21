package movie

import (
	"strings"
	"unicode"
)

// MatchCastWithTMDB привязывает актёров состава Кинопоиска к людям TMDB из
// титров той же работы. Сравнение идёт внутри одной работы, поэтому
// совпадения имени достаточно: однофамильцы с одинаковым написанием в
// одних титрах не встречаются. Найденный актёр получает TMDB id и остаётся
// с id Кинопоиска — так справочник свяжет обе записи; кого в TMDB нет,
// остаётся актёром Кинопоиска. Порядок, русские имена и персонажи — из
// Кинопоиска; фото и латинское имя — из TMDB, если они там есть.
func MatchCastWithTMDB(kinopoisk, tmdb []CastMember) []CastMember {
	out := make([]CastMember, len(kinopoisk))
	copy(out, kinopoisk)
	if len(tmdb) == 0 {
		return out
	}
	byName := make(map[string]CastMember, 2*len(tmdb))
	ambiguous := map[string]bool{}
	for _, t := range tmdb {
		if t.TMDBID <= 0 {
			continue
		}
		for _, key := range personNameKeys(t.Name, t.OriginalName) {
			if prev, ok := byName[key]; ok && prev.TMDBID != t.TMDBID {
				ambiguous[key] = true
				continue
			}
			byName[key] = t
		}
	}
	used := map[int32]bool{}
	for i := range out {
		c := &out[i]
		if c.TMDBID > 0 || c.KinopoiskID <= 0 {
			continue
		}
		var t CastMember
		for _, key := range personNameKeys(c.Name, c.OriginalName) {
			if candidate, ok := byName[key]; ok && !ambiguous[key] {
				t = candidate
				break
			}
		}
		if t.TMDBID <= 0 || used[t.TMDBID] {
			continue
		}
		used[t.TMDBID] = true
		c.TMDBID = t.TMDBID
		if original := strings.TrimSpace(t.OriginalName); original != "" && !HasCyrillic(original) {
			c.OriginalName = original
		}
		if t.ProfilePath != "" {
			c.ProfilePath = t.ProfilePath
		}
	}
	return out
}

// personNameKeys — ключи сравнения имени: без регистра, пробелов,
// пунктуации и диакритики, «ё» равна «е».
func personNameKeys(names ...string) []string {
	keys := make([]string, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		key := normalizePersonName(name)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
	}
	return keys
}

func normalizePersonName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if folded, ok := nameFold[r]; ok {
			r = folded
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var nameFold = map[rune]rune{
	'ё': 'е', 'й': 'и',
	'á': 'a', 'à': 'a', 'â': 'a', 'ä': 'a', 'ã': 'a', 'å': 'a', 'ā': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e', 'ē': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i', 'ī': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'ö': 'o', 'õ': 'o', 'ø': 'o', 'ō': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ū': 'u',
	'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y', 'ł': 'l', 'ś': 's', 'š': 's', 'ž': 'z', 'č': 'c',
}
