package fetch

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/enetx/g"
	"github.com/enetx/surf"
)

type FetchResult struct {
	Body        string
	ContentType string
	StatusCode  int
}

func Fetch(rawURL string, accept string) (*FetchResult, error) {
	client := surf.NewClient().Builder().Impersonate().Chrome().Build().Unwrap()
	defer client.Close()

	req := client.Get(g.NewString(rawURL))
	if accept != "" {
		req.SetHeaders(g.NewString("Accept"), g.NewString(accept))
	}

	result := req.Do()
	if result.IsErr() {
		return nil, result.Err()
	}
	resp := result.Ok()
	defer resp.Body.Close()

	contentType := string(resp.Headers.Get(g.NewString("Content-Type")))
	statusCode := int(resp.StatusCode)

	bodyResult := resp.Body.String()
	if bodyResult.IsErr() {
		return nil, bodyResult.Err()
	}

	return &FetchResult{
		Body:        string(bodyResult.Ok()),
		ContentType: contentType,
		StatusCode:  statusCode,
	}, nil
}

func FetchJSON[T any](rawURL string) (T, error) {
	var result T

	res, err := Fetch(rawURL, "application/json")
	if err != nil {
		return result, err
	}
	if res.StatusCode >= http.StatusBadRequest {
		return result, fmt.Errorf("unexpected status %d from %s", res.StatusCode, rawURL)
	}
	if err := json.Unmarshal([]byte(res.Body), &result); err != nil {
		return result, err
	}

	return result, nil
}
