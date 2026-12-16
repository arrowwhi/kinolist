package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/domain/tag"
	"github.com/arrowwhi/kinolist/internal/transport/http/converter"
	"github.com/arrowwhi/kinolist/internal/transport/http/middleware"
)

type tagsStub struct {
	items     []tag.Tag
	err       error
	userID    int64
	id        int64
	name      string
	emoji     string
	favorite  bool
	upd       tag.Update
	tagIDs    []int64
	setCalled bool
	deleted   bool
}

func (s *tagsStub) List(_ context.Context, userID int64) ([]tag.Tag, error) {
	s.userID = userID
	return s.items, s.err
}

func (s *tagsStub) Get(_ context.Context, userID, id int64) (tag.Tag, error) {
	s.userID, s.id = userID, id
	if s.err != nil {
		return tag.Tag{}, s.err
	}
	return tag.Tag{ID: id, Name: "Новогоднее", Emoji: "🎄", IsFavorite: true, WantToWatchCount: 4, WatchedCount: 3}, nil
}

func (s *tagsStub) Create(_ context.Context, userID int64, name, emoji string, favorite bool) (tag.Tag, error) {
	s.userID, s.name, s.emoji, s.favorite = userID, name, emoji, favorite
	if s.err != nil {
		return tag.Tag{}, s.err
	}
	return tag.Tag{ID: 12, Name: name, Emoji: tag.DefaultEmoji, IsFavorite: favorite}, nil
}

func (s *tagsStub) Update(_ context.Context, userID, id int64, upd tag.Update) (tag.Tag, error) {
	s.userID, s.id, s.upd = userID, id, upd
	if s.err != nil {
		return tag.Tag{}, s.err
	}
	return tag.Tag{ID: id, Name: "Летнее", Emoji: "☀️", WatchedCount: 2}, nil
}

func (s *tagsStub) Delete(_ context.Context, userID, id int64) error {
	s.userID, s.id, s.deleted = userID, id, true
	return s.err
}

func (s *tagsStub) SetMovieTags(_ context.Context, userID, userMovieID int64, tagIDs []int64) (movie.UserMovie, error) {
	s.userID, s.id, s.tagIDs, s.setCalled = userID, userMovieID, tagIDs, true
	if s.err != nil {
		return movie.UserMovie{}, s.err
	}
	return movie.UserMovie{ID: userMovieID, Status: movie.StatusWatched, Tags: []tag.Tag{{ID: 3, Name: "Кино", Emoji: "🎬", IsFavorite: true}}}, nil
}

var _ tagsUseCase = (*tagsStub)(nil)

func tagsRouter(stub *tagsStub) http.Handler {
	h := NewTags(stub)
	r := chi.NewRouter()
	r.Use(middleware.TelegramAuth("test-token", func(context.Context, middleware.Identity) (int64, error) { return 7, nil }))
	r.Get("/tags", h.List)
	r.Post("/tags", h.Create)
	r.Get("/tags/{id}", h.Get)
	r.Patch("/tags/{id}", h.Update)
	r.Delete("/tags/{id}", h.Delete)
	r.Put("/movies/{id}/tags", h.SetMovieTags)
	return r
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", w.Body.String(), err)
	}
	return body.Code
}

func TestTagsHTTPListReturnsEmptyArray(t *testing.T) {
	stub := &tagsStub{}
	w := serveDirectors(t, tagsRouter(stub), http.MethodGet, "/tags", "")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"items":[]}` || stub.userID != 7 {
		t.Fatalf("response %d %s", w.Code, w.Body.String())
	}
}

func TestTagsHTTPListShape(t *testing.T) {
	stub := &tagsStub{items: []tag.Tag{{ID: 12, Name: "Новогоднее", Emoji: "🎄", IsFavorite: true, WantToWatchCount: 4, WatchedCount: 3}}}
	w := serveDirectors(t, tagsRouter(stub), http.MethodGet, "/tags", "")
	var got map[string][]map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"id": 12.0, "name": "Новогоднее", "emoji": "🎄", "is_favorite": true, "want_to_watch_count": 4.0, "watched_count": 3.0}
	if w.Code != 200 || len(got["items"]) != 1 || !reflect.DeepEqual(got["items"][0], want) {
		t.Fatalf("response %d %s", w.Code, w.Body.String())
	}
}

func TestTagsHTTPCreate(t *testing.T) {
	stub := &tagsStub{}
	r := tagsRouter(stub)

	w := serveDirectors(t, r, http.MethodPost, "/tags", `{"name":"Новогоднее","is_favorite":true}`)
	if w.Code != http.StatusCreated || stub.name != "Новогоднее" || stub.emoji != "" || !stub.favorite || stub.userID != 7 {
		t.Fatalf("response %d %s stub %+v", w.Code, w.Body.String(), stub)
	}
	serveDirectors(t, r, http.MethodPost, "/tags", `{"name":"Кино","emoji":"🎬"}`)
	if stub.emoji != "🎬" || stub.favorite {
		t.Fatalf("stub %+v", stub)
	}

	for body, code := range map[string]string{`{"name":`: "bad_request", `{"name":"x","color":"red"}`: "bad_request"} {
		if w := serveDirectors(t, r, http.MethodPost, "/tags", body); w.Code != 400 || errorCode(t, w) != code {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body.String())
		}
	}

	cases := []struct {
		err    error
		status int
		code   string
	}{
		{tag.ErrInvalidName, 400, "invalid_tag_name"},
		{tag.ErrInvalidEmoji, 400, "invalid_tag_emoji"},
		{tag.ErrAlreadyExists, 409, "tag_already_exists"},
		{tag.ErrLimitReached, 409, "tag_limit_reached"},
	}
	for _, tc := range cases {
		w := serveDirectors(t, tagsRouter(&tagsStub{err: tc.err}), http.MethodPost, "/tags", `{"name":"x"}`)
		if w.Code != tc.status || errorCode(t, w) != tc.code {
			t.Fatalf("%v: %d %s", tc.err, w.Code, w.Body.String())
		}
	}
}

func TestTagsHTTPGet(t *testing.T) {
	stub := &tagsStub{}
	w := serveDirectors(t, tagsRouter(stub), http.MethodGet, "/tags/12", "")
	if w.Code != 200 || stub.id != 12 || !strings.Contains(w.Body.String(), `"want_to_watch_count":4`) {
		t.Fatalf("response %d %s", w.Code, w.Body.String())
	}
	for _, path := range []string{"/tags/abc", "/tags/0", "/tags/-3"} {
		if w := serveDirectors(t, tagsRouter(&tagsStub{}), http.MethodGet, path, ""); w.Code != 404 || errorCode(t, w) != "tag_not_found" {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	if w := serveDirectors(t, tagsRouter(&tagsStub{err: tag.ErrNotFound}), http.MethodGet, "/tags/99", ""); w.Code != 404 || errorCode(t, w) != "tag_not_found" {
		t.Fatalf("foreign: %d %s", w.Code, w.Body.String())
	}
}

func TestTagsHTTPUpdate(t *testing.T) {
	stub := &tagsStub{}
	r := tagsRouter(stub)
	w := serveDirectors(t, r, http.MethodPatch, "/tags/5", `{"emoji":"","is_favorite":false}`)
	if w.Code != 200 || stub.id != 5 || stub.upd.Name != nil || stub.upd.Emoji == nil || *stub.upd.Emoji != "" ||
		stub.upd.IsFavorite == nil || *stub.upd.IsFavorite {
		t.Fatalf("response %d %s upd %+v", w.Code, w.Body.String(), stub.upd)
	}
	if !strings.Contains(w.Body.String(), `"watched_count":2`) {
		t.Fatalf("body %s", w.Body.String())
	}
	if w := serveDirectors(t, r, http.MethodPatch, "/tags/5", `{"title":"x"}`); w.Code != 400 || errorCode(t, w) != "bad_request" {
		t.Fatalf("unknown field: %d %s", w.Code, w.Body.String())
	}
	if w := serveDirectors(t, r, http.MethodPatch, "/tags/x", `{"name":"x"}`); w.Code != 404 || errorCode(t, w) != "tag_not_found" {
		t.Fatalf("bad id: %d %s", w.Code, w.Body.String())
	}
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{tag.ErrEmptyUpdate, 400, "empty_update"},
		{tag.ErrNotFound, 404, "tag_not_found"},
		{tag.ErrAlreadyExists, 409, "tag_already_exists"},
	}
	for _, tc := range cases {
		w := serveDirectors(t, tagsRouter(&tagsStub{err: tc.err}), http.MethodPatch, "/tags/5", `{}`)
		if w.Code != tc.status || errorCode(t, w) != tc.code {
			t.Fatalf("%v: %d %s", tc.err, w.Code, w.Body.String())
		}
	}
}

func TestTagsHTTPDelete(t *testing.T) {
	stub := &tagsStub{}
	w := serveDirectors(t, tagsRouter(stub), http.MethodDelete, "/tags/5", "")
	if w.Code != http.StatusNoContent || !stub.deleted || stub.id != 5 || w.Body.Len() != 0 {
		t.Fatalf("response %d %s", w.Code, w.Body.String())
	}
	if w := serveDirectors(t, tagsRouter(&tagsStub{err: tag.ErrNotFound}), http.MethodDelete, "/tags/5", ""); w.Code != 404 {
		t.Fatalf("foreign: %d", w.Code)
	}
}

func TestTagsHTTPSetMovieTags(t *testing.T) {
	stub := &tagsStub{}
	r := tagsRouter(stub)
	w := serveDirectors(t, r, http.MethodPut, "/movies/10/tags", `{"tag_ids":[3,12,3]}`)
	if w.Code != 200 || stub.id != 10 || !reflect.DeepEqual(stub.tagIDs, []int64{3, 12, 3}) {
		t.Fatalf("response %d %s ids %v", w.Code, w.Body.String(), stub.tagIDs)
	}
	var got struct {
		Tags []map[string]any `json:"tags"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"id": 3.0, "name": "Кино", "emoji": "🎬", "is_favorite": true}
	if len(got.Tags) != 1 || !reflect.DeepEqual(got.Tags[0], want) {
		t.Fatalf("tags %s", w.Body.String())
	}

	if w := serveDirectors(t, r, http.MethodPut, "/movies/10/tags", `{"tag_ids":[]}`); w.Code != 200 || stub.tagIDs == nil || len(stub.tagIDs) != 0 {
		t.Fatalf("empty: %d %v", w.Code, stub.tagIDs)
	}

	for _, body := range []string{`{}`, `{"tag_ids":null}`, `{"tag_ids":"3"}`, `{"tag_ids":[1],"x":1}`, `[`} {
		stub := &tagsStub{}
		if w := serveDirectors(t, tagsRouter(stub), http.MethodPut, "/movies/10/tags", body); w.Code != 400 || errorCode(t, w) != "bad_request" || stub.setCalled {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body.String())
		}
	}
	if w := serveDirectors(t, tagsRouter(&tagsStub{}), http.MethodPut, "/movies/abc/tags", `{"tag_ids":[]}`); w.Code != 404 || errorCode(t, w) != "movie_not_found" {
		t.Fatalf("bad movie id: %d %s", w.Code, w.Body.String())
	}
	if w := serveDirectors(t, tagsRouter(&tagsStub{err: tag.ErrUnknownTag}), http.MethodPut, "/movies/10/tags", `{"tag_ids":[99]}`); w.Code != 400 || errorCode(t, w) != "unknown_tag" {
		t.Fatalf("unknown tag: %d %s", w.Code, w.Body.String())
	}
	if w := serveDirectors(t, tagsRouter(&tagsStub{err: movie.ErrNotFound}), http.MethodPut, "/movies/10/tags", `{"tag_ids":[3]}`); w.Code != 404 || errorCode(t, w) != "movie_not_found" {
		t.Fatalf("foreign movie: %d %s", w.Code, w.Body.String())
	}
}

func TestTagsHTTPRequiresAuth(t *testing.T) {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/tags", nil)
	w := httptest.NewRecorder()
	tagsRouter(&tagsStub{}).ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatalf("status %d", w.Code)
	}
}

func TestUserMovieJSONAlwaysHasTagsArray(t *testing.T) {
	b, err := json.Marshal(converter.UserMovie(movie.UserMovie{ID: 1, AddedAt: time.Now()}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"tags":[]`) {
		t.Fatalf("json %s", b)
	}
}

func TestParseFilterTagIDs(t *testing.T) {
	f, err := parseFilter(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/movies?tag_ids=3,12,3&director_ids=5&status=watched", nil), 7)
	if err != nil || !reflect.DeepEqual(f.TagIDs, []int64{3, 12}) || !reflect.DeepEqual(f.DirectorIDs, []int64{5}) || f.Status != movie.StatusWatched {
		t.Fatalf("filter %+v %v", f, err)
	}
	if f, err := parseFilter(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/movies", nil), 7); err != nil || f.TagIDs != nil {
		t.Fatalf("no tags: %+v %v", f, err)
	}
	tooMany := strings.TrimSuffix(strings.Repeat("1,", movie.MaxLimit+1), ",")
	for _, raw := range []string{"x", "0", "-1", "3,,4", tooMany} {
		if _, err := parseFilter(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/movies?tag_ids="+raw, nil), 7); err == nil {
			t.Fatalf("%q must be rejected", raw)
		}
	}
}
