// Package converter переводит доменные модели в DTO и обратно.
// Это единственное место, где домен встречается с представлением.
package converter

import (
	"strings"
	"time"

	"github.com/arrowwhi/kinolist/internal/domain/enrichment"
	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/domain/tag"
	"github.com/arrowwhi/kinolist/internal/domain/user"
	"github.com/arrowwhi/kinolist/internal/transport/http/dto"
	"github.com/arrowwhi/kinolist/internal/usecase/collection"
)

// tmdbImageBase — база для постеров TMDB. Домен хранит только путь,
// чтобы смена размера картинки не требовала переписывать базу.
const tmdbImageBase = "https://image.tmdb.org/t/p/w500"

// PosterURL достраивает путь TMDB до полного адреса; Кинопоиск отдаёт
// абсолютную ссылку и остаётся как есть.
func PosterURL(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return tmdbImageBase + path
}

func Genre(g movie.Genre) dto.Genre {
	return dto.Genre{ID: g.ID, NameRU: g.NameRU, NameEN: g.NameEN}
}

func Genres(genres []movie.Genre) []dto.Genre {
	out := make([]dto.Genre, 0, len(genres))
	for _, g := range genres {
		out = append(out, Genre(g))
	}
	return out
}

func Movie(m movie.Movie) dto.Movie {
	return dto.Movie{
		Directors: Directors(m.Directors), Cast: Cast(m.Cast),
		MediaType: string(m.MediaType.Normalize()), SeasonCount: m.SeasonCount,
		ID: m.ID, TMDBID: m.TMDBID, KinopoiskID: m.KinopoiskID,
		Title: m.Title, OriginalTitle: m.OriginalTitle, Year: m.Year,
		Overview: m.Overview, PosterURL: PosterURL(m.PosterPath),
		RuntimeMin: m.RuntimeMin, Rating: m.Rating, Genres: Genres(m.Genres),
		RatingProvider: string(m.RatingProvider), RatingVoteCount: m.RatingVoteCount,
	}
}

func UserMovie(um movie.UserMovie) dto.UserMovie {
	out := dto.UserMovie{
		ID: um.ID, Movie: Movie(um.Movie), Status: string(um.Status),
		UserRating: um.UserRating, Note: um.Note, Review: um.Review,
		Source: string(um.Source), SourceURL: um.SourceURL,
		AddedAt: um.AddedAt.UTC().Format(time.RFC3339),
		Tags:    TagRefs(um.Tags),
	}
	if um.WatchedAt != nil {
		out.WatchedAt = um.WatchedAt.UTC().Format(time.RFC3339)
	}
	return out
}

// TagRefs — теги карточки; всегда непустой срез, чтобы в JSON был [].
func TagRefs(tags []tag.Tag) []dto.TagRef {
	out := make([]dto.TagRef, 0, len(tags))
	for _, t := range tags {
		out = append(out, dto.TagRef{ID: t.ID, Name: t.Name, Emoji: t.Emoji, IsFavorite: t.IsFavorite})
	}
	return out
}

func Tag(t tag.Tag) dto.Tag {
	return dto.Tag{
		ID: t.ID, Name: t.Name, Emoji: t.Emoji, IsFavorite: t.IsFavorite,
		WantToWatchCount: t.WantToWatchCount, WatchedCount: t.WatchedCount,
	}
}

func TagList(tags []tag.Tag) dto.TagList {
	items := make([]dto.Tag, 0, len(tags))
	for _, t := range tags {
		items = append(items, Tag(t))
	}
	return dto.TagList{Items: items}
}

// TagUpdate переводит PATCH-тело тега в доменное изменение.
func TagUpdate(req dto.UpdateTagRequest) tag.Update {
	return tag.Update{Name: req.Name, Emoji: req.Emoji, IsFavorite: req.IsFavorite}
}

func MovieList(p collection.Page) dto.MovieList {
	items := make([]dto.UserMovie, 0, len(p.Items))
	for _, um := range p.Items {
		items = append(items, UserMovie(um))
	}
	return dto.MovieList{
		Items: items, Total: p.Total, Limit: p.Limit, Offset: p.Offset,
		Summary: dto.Summary{MovieCount: p.Summary.MovieCount, RatedCount: p.Summary.RatedCount, AverageUserRating: p.Summary.AverageUserRating},
	}
}

func Candidate(c movie.Candidate) dto.Candidate {
	return dto.Candidate{
		Directors: Directors(c.Directors), Cast: Cast(c.Cast),
		MediaType: string(c.MediaType.Normalize()), SeasonCount: c.SeasonCount,
		Provider: string(c.Provider), ExternalID: c.ExternalID,
		Title: c.Title, Year: c.Year, Overview: c.Overview,
		OriginalTitle: c.OriginalTitle, RuntimeMin: c.RuntimeMin, RatingProvider: string(c.RatingProvider), RatingVoteCount: c.RatingVoteCount, Genres: []dto.Genre{},
		PosterURL: PosterURL(c.PosterPath), Rating: c.Rating,
	}
}

func Job(j enrichment.Job) dto.Job {
	candidates := make([]dto.Candidate, 0, len(j.Candidates))
	for _, c := range j.Candidates {
		candidates = append(candidates, Candidate(c))
	}

	return dto.Job{
		ID: j.ID, Kind: string(j.Kind), Status: string(j.Status),
		QueryTitle: j.QueryTitle, QueryYear: j.QueryYear,
		SourceURL: j.SourceURL, Candidates: candidates,
	}
}

func Me(u user.User) dto.Me {
	return dto.Me{ID: u.ID, Username: u.Username, FirstName: u.FirstName}
}

// Update переводит частичное обновление из DTO в доменную форму.
func Update(req dto.UpdateMovieRequest) movie.Update {
	upd := movie.Update{UserRating: req.UserRating, Note: req.Note, Review: req.Review}
	if req.Status != nil {
		s := movie.Status(*req.Status)
		upd.Status = &s
	}
	return upd
}

func Directors(items []movie.Director) []dto.Director {
	out := make([]dto.Director, 0, len(items))
	for _, d := range items {
		out = append(out, dto.Director{ID: d.ID, TMDBID: d.TMDBID, KinopoiskID: d.KinopoiskID, Name: d.Name, OriginalName: d.OriginalName})
	}
	return out
}

func Cast(items []movie.CastMember) []dto.CastMember {
	out := make([]dto.CastMember, 0, len(items))
	for _, c := range items {
		out = append(out, dto.CastMember{
			ID: c.ID, TMDBID: c.TMDBID, KinopoiskID: c.KinopoiskID, Name: c.Name, OriginalName: c.OriginalName,
			Character: c.Character, PhotoURL: PosterURL(c.ProfilePath),
		})
	}
	return out
}

func DirectorStats(d movie.DirectorStats) dto.DirectorStats {
	return dto.DirectorStats{Director: dto.Director{ID: d.ID, TMDBID: d.TMDBID, KinopoiskID: d.KinopoiskID, Name: d.Name, OriginalName: d.OriginalName}, TotalCount: d.TotalCount, WantToWatchCount: d.WantToWatchCount, WatchedCount: d.WatchedCount, RatedCount: d.RatedCount, AverageUserRating: d.AverageUserRating}
}
