package img

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"public-apis/internal/lib/cache"
	"public-apis/internal/lib/fetch"

	"github.com/go-chi/chi/v5"
)

const (
	cdnRoot     = "https://cdn.jsdelivr.net/gh/0x-jerry/static/"
	repoTreeURL = "https://api.github.com/repos/0x-jerry/static/git/trees/main?recursive=1"
	cacheTTL    = 24 * time.Hour
)

type treeResponse struct {
	Tree []treeItem `json:"tree"`
}

type treeItem struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type Handler struct {
	images *cache.Cache[[]string]
}

func New() http.Handler {
	h := &Handler{images: cache.New[[]string]()}

	r := chi.NewRouter()
	r.Get("/", h.redirect)
	return r
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	imageURL, err := h.imageURL(r.URL.Query().Get("i"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, imageURL, http.StatusFound)
}

func (h *Handler) imageURL(id string) (string, error) {
	images, err := h.images.Get(repoTreeURL, cacheTTL, func() ([]string, error) {
		resp, err := fetch.FetchJSON[treeResponse](repoTreeURL)
		if err != nil {
			return nil, err
		}

		var result []string
		for _, item := range resp.Tree {
			if item.Type == "blob" && strings.HasPrefix(item.Path, "images/") {
				result = append(result, cdnRoot+item.Path)
			}
		}
		return result, nil
	})
	if err != nil {
		return "", err
	}
	if len(images) == 0 {
		return "", errors.New("no images found")
	}

	return pickImage(images, id), nil
}

func pickImage(images []string, id string) string {
	if id == "" {
		id = "__default__"
	}

	var idx int64
	for _, c := range id {
		idx += int64(c)
	}

	return images[idx%int64(len(images))]
}
