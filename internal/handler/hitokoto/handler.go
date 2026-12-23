package hitokoto

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"public-apis/internal/lib/cache"
	"public-apis/internal/lib/fetch"

	"github.com/go-chi/chi/v5"
)

const (
	cdnRoot  = "https://cdn.jsdelivr.net/gh/hitokoto-osc/sentences-bundle@latest"
	cacheTTL = 30 * 24 * time.Hour
)

var categoryKeys = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}

type Category struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	Key       string `json:"key"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Path      string `json:"path"`
}

type Sentence struct {
	ID         int    `json:"id"`
	UUID       string `json:"uuid"`
	Hitokoto   string `json:"hitokoto"`
	Type       string `json:"type"`
	From       string `json:"from,omitempty"`
	FromWho    string `json:"from_who,omitempty"`
	Creator    string `json:"creator"`
	CreatorUID int    `json:"creator_uid"`
	Reviewer   int    `json:"reviewer"`
	CommitFrom string `json:"commit_from"`
}

type Handler struct {
	categories *cache.Cache[[]Category]
	sentences  *cache.Cache[[]Sentence]
}

func New() http.Handler {
	h := &Handler{
		categories: cache.New[[]Category](),
		sentences:  cache.New[[]Sentence](),
	}

	r := chi.NewRouter()
	r.Get("/", h.random)
	return r
}

func (h *Handler) random(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("t")
	if !validCategory(category) {
		category = categoryKeys[rand.IntN(len(categoryKeys))]
	}

	sentence, err := h.getSentence(category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]Sentence{"data": sentence})
}

func (h *Handler) getSentence(category string) (Sentence, error) {
	sentences, err := h.getSentences(category)
	if err != nil {
		return Sentence{}, err
	}
	if len(sentences) == 0 {
		return Sentence{}, errors.New("no sentences found")
	}
	return sentences[rand.IntN(len(sentences))], nil
}

func (h *Handler) getSentences(category string) ([]Sentence, error) {
	categoriesURL := cdnRoot + "/categories.json"
	categories, err := h.categories.Get(categoriesURL, cacheTTL, func() ([]Category, error) {
		return fetch.FetchJSON[[]Category](categoriesURL)
	})
	if err != nil {
		return nil, err
	}

	var cat *Category
	for i := range categories {
		if categories[i].Key == category {
			cat = &categories[i]
			break
		}
	}
	if cat == nil {
		if len(categories) == 0 {
			return nil, errors.New("no categories found")
		}
		cat = &categories[0]
	}

	sentencesURL := resolveURL(cat.Path)
	return h.sentences.Get(sentencesURL, cacheTTL, func() ([]Sentence, error) {
		return fetch.FetchJSON[[]Sentence](sentencesURL)
	})
}

func resolveURL(path string) string {
	path = strings.TrimPrefix(path, ".")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return cdnRoot + path
}

func validCategory(c string) bool {
	for _, key := range categoryKeys {
		if key == c {
			return true
		}
	}
	return false
}
