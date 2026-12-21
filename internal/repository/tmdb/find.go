package tmdb

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
)

// CastByIMDb находит работу TMDB по IMDb id и отдаёт её полный актёрский
// состав в порядке титров. Работы нет — movie.ErrNotFound.
func (c *Client) CastByIMDb(ctx context.Context, imdbID string, mediaType movie.MediaType) ([]movie.CastMember, error) {
	imdbID = strings.TrimSpace(imdbID)
	if !strings.HasPrefix(imdbID, "tt") || len(imdbID) < 3 {
		return nil, movie.ErrNotFound
	}
	if !mediaType.Valid() {
		return nil, movie.ErrInvalidMediaType
	}
	var found struct {
		Movies []struct {
			ID int32 `json:"id"`
		} `json:"movie_results"`
		TV []struct {
			ID int32 `json:"id"`
		} `json:"tv_results"`
	}
	params := url.Values{paramLanguage: {c.language}, "external_source": {"imdb_id"}}
	if err := c.get(ctx, "/find/"+url.PathEscape(imdbID), params, &found); err != nil {
		return nil, err
	}
	var id int32
	switch {
	case mediaType == movie.MediaTV && len(found.TV) > 0:
		id = found.TV[0].ID
	case mediaType == movie.MediaMovie && len(found.Movies) > 0:
		id = found.Movies[0].ID
	}
	if id <= 0 {
		return nil, movie.ErrNotFound
	}

	path := "/movie/" + strconv.Itoa(int(id)) + "/credits"
	if mediaType == movie.MediaTV {
		path = "/tv/" + strconv.Itoa(int(id)) + "/aggregate_credits"
	}
	var credits creditsResponse
	if err := c.get(ctx, path, url.Values{paramLanguage: {c.language}}, &credits); err != nil {
		return nil, err
	}
	return credits.fullCast(), nil
}
