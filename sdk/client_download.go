package sdk

import (
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"net/url"
)

// maxDownload bounds a binary answer (a document PDF, the Wizard package).
const maxDownload = 512 << 20

// Download is a binary answer of the API, such as a PDF or a ZIP.
type Download struct {
	Body        []byte
	ContentType string
	// Filename is the name from Content-Disposition, empty without one.
	Filename string
}

// download performs one authenticated GET for a binary answer, with the same
// retries on 429/503 and the same new token on 401 as do. A non-2xx answer becomes an *APIError.
func (c *Client) download(ctx context.Context, path string, query url.Values, headers map[string]string) (*Download, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	renewed := false

	for attempt := 1; ; attempt++ {
		jwt, err := c.token(ctx)
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiBase+path, http.NoBody)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+jwt)

		if c.userAgent != "" {
			req.Header.Set("User-Agent", c.userAgent)
		}

		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}

		raw, err := readBounded(resp.Body, maxDownload, http.MethodGet, path)
		_ = resp.Body.Close()

		if err != nil {
			return nil, err
		}

		if resp.StatusCode == http.StatusUnauthorized && !renewed && c.forgetToken(jwt) {
			renewed = true
			continue
		}

		retry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable
		if retry && attempt < maxAttempts {
			if err := c.waitForRetry(ctx, resp, attempt); err != nil {
				return nil, err
			}

			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return nil, apiErrorFrom(resp.StatusCode, raw)
		}

		return &Download{
			Body:        raw,
			ContentType: resp.Header.Get("Content-Type"),
			Filename:    filenameFrom(resp.Header.Get("Content-Disposition")),
		}, nil
	}
}

// apiErrorFrom turns a non-2xx answer into an *APIError with the API's code.
func apiErrorFrom(status int, raw []byte) *APIError {
	apiErr := &APIError{Status: status, Code: "unknown"}

	var e struct {
		Error    string `json:"error"`
		ClientIP string `json:"client_ip"`
		Index    *int   `json:"index"`
	}
	if json.Unmarshal(raw, &e) == nil && e.Error != "" {
		apiErr.Code = e.Error
		apiErr.ClientIP = e.ClientIP
		apiErr.Index = e.Index
	}

	return apiErr
}

func filenameFrom(disposition string) string {
	if disposition == "" {
		return ""
	}

	_, params, err := mime.ParseMediaType(disposition)
	if err != nil {
		return ""
	}

	return params["filename"]
}
