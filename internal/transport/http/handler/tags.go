package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/domain/tag"
	"github.com/arrowwhi/kinolist/internal/domain/user"
	"github.com/arrowwhi/kinolist/internal/pkg/errmap"
	"github.com/arrowwhi/kinolist/internal/transport/http/converter"
	"github.com/arrowwhi/kinolist/internal/transport/http/dto"
	"github.com/arrowwhi/kinolist/internal/transport/http/middleware"
)

type tagsUseCase interface {
	List(ctx context.Context, userID int64) ([]tag.Tag, error)
	Get(ctx context.Context, userID, id int64) (tag.Tag, error)
	Create(ctx context.Context, userID int64, name, emoji string, isFavorite bool) (tag.Tag, error)
	Update(ctx context.Context, userID, id int64, upd tag.Update) (tag.Tag, error)
	Delete(ctx context.Context, userID, id int64) error
	SetMovieTags(ctx context.Context, userID, userMovieID int64, tagIDs []int64) (movie.UserMovie, error)
}

// Tags — личные теги пользователя и набор тегов записи коллекции.
type Tags struct {
	uc tagsUseCase
}

func NewTags(uc tagsUseCase) *Tags {
	return &Tags{uc: uc}
}

func (h *Tags) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, r, user.ErrInvalidTelegram)
		return
	}
	items, err := h.uc.List(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, converter.TagList(items))
}

func (h *Tags) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, r, user.ErrInvalidTelegram)
		return
	}
	var req dto.CreateTagRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, r, errmap.ErrBadRequest)
		return
	}
	var emoji string
	if req.Emoji != nil {
		emoji = *req.Emoji
	}
	favorite := req.IsFavorite != nil && *req.IsFavorite

	t, err := h.uc.Create(r.Context(), userID, req.Name, emoji, favorite)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, converter.Tag(t))
}

func (h *Tags) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, r, user.ErrInvalidTelegram)
		return
	}
	id, err := tagPathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	t, err := h.uc.Get(r.Context(), userID, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, converter.Tag(t))
}

func (h *Tags) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, r, user.ErrInvalidTelegram)
		return
	}
	id, err := tagPathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var req dto.UpdateTagRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, r, errmap.ErrBadRequest)
		return
	}
	t, err := h.uc.Update(r.Context(), userID, id, converter.TagUpdate(req))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, converter.Tag(t))
}

func (h *Tags) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, r, user.ErrInvalidTelegram)
		return
	}
	id, err := tagPathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := h.uc.Delete(r.Context(), userID, id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// SetMovieTags заменяет набор тегов записи коллекции целиком.
func (h *Tags) SetMovieTags(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, r, user.ErrInvalidTelegram)
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var req dto.SetMovieTagsRequest
	if err := decodeJSON(r, &req); err != nil || req.TagIDs == nil {
		writeError(w, r, errmap.ErrBadRequest)
		return
	}
	um, err := h.uc.SetMovieTags(r.Context(), userID, id, *req.TagIDs)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, converter.UserMovie(um))
}

// tagPathID — id тега из пути; нечисловой или ≤ 0 id означает «нет тега».
func tagPathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, tag.ErrNotFound
	}
	return id, nil
}
