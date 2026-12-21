package movie

import "testing"

func TestMatchCastWithTMDB(t *testing.T) {
	kp := []CastMember{
		{KinopoiskID: 22692, Name: "Джейк Джилленхол", OriginalName: "Jake Gyllenhaal", Character: "Дэнни", ProfilePath: "https://kp/22692.jpg"},
		{KinopoiskID: 1919520, Name: "Дилан О’Брайен", OriginalName: "Dylan O'Brien"},
		{KinopoiskID: 1599, Name: "Эйса Гонсалес", OriginalName: "Eiza Gonzalez"},
		{KinopoiskID: 450, Name: "Пётр Фёдоров", OriginalName: "Пётр Фёдоров"},
		{KinopoiskID: 777, Name: "Нет в TMDB", OriginalName: "Not In TMDB"},
	}
	tmdb := []CastMember{
		{TMDBID: 1, Name: "Яхья Абдул-Матин II", OriginalName: "Yahya Abdul-Mateen II"},
		{TMDBID: 131, Name: "Джейк Джилленхол", OriginalName: "Jake Gyllenhaal", ProfilePath: "/jake.jpg"},
		{TMDBID: 2, Name: "Dylan O’Brien", OriginalName: "Dylan O’Brien"},
		{TMDBID: 3, Name: "Эйса Гонсалес", OriginalName: "Eiza González"},
		{TMDBID: 4, Name: "Петр Федоров", OriginalName: "Петр Федоров"},
	}
	got := MatchCastWithTMDB(kp, tmdb)
	if len(got) != len(kp) {
		t.Fatalf("len: %d", len(got))
	}
	jake := got[0]
	if jake.TMDBID != 131 || jake.KinopoiskID != 22692 || jake.Name != "Джейк Джилленхол" || jake.Character != "Дэнни" ||
		jake.OriginalName != "Jake Gyllenhaal" || jake.ProfilePath != "/jake.jpg" {
		t.Fatalf("jake: %+v", jake)
	}
	if got[1].TMDBID != 2 || got[2].TMDBID != 3 || got[2].OriginalName != "Eiza González" || got[3].TMDBID != 4 || got[3].OriginalName != "Пётр Фёдоров" {
		t.Fatalf("matches: %+v", got)
	}
	if got[4].TMDBID != 0 || got[4].KinopoiskID != 777 || got[4].Name != "Нет в TMDB" {
		t.Fatalf("unknown actor must stay a Kinopoisk one: %+v", got[4])
	}
	if kp[0].TMDBID != 0 {
		t.Fatal("input must not be modified")
	}
}

func TestMatchCastWithTMDBSkipsAmbiguousNames(t *testing.T) {
	kp := []CastMember{{KinopoiskID: 1, Name: "Джон Смит", OriginalName: "John Smith"}}
	tmdb := []CastMember{
		{TMDBID: 10, Name: "Джон Смит", OriginalName: "John Smith"},
		{TMDBID: 11, Name: "Джон Смит", OriginalName: "John Smith"},
	}
	if got := MatchCastWithTMDB(kp, tmdb); got[0].TMDBID != 0 {
		t.Fatalf("namesakes must not be guessed: %+v", got[0])
	}
	if got := MatchCastWithTMDB(kp, nil); got[0].TMDBID != 0 || got[0].KinopoiskID != 1 {
		t.Fatalf("no tmdb cast: %+v", got[0])
	}
}
