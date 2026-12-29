package palette

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	EstimatePath       = "/v1/palette-estimates"
	DefaultTimeout     = 8 * time.Second
	MaxResponseBytes   = 64 << 10
	MaxSuggestedColors = 12
	MaxModelVersionLen = 64
)

var (
	ErrNotConfigured = errors.New("palette: service address is not configured")
	ErrUnavailable   = errors.New("palette: service is unavailable")
	ErrServiceFailed = errors.New("palette: service returned an error")
	ErrBadResponse   = errors.New("palette: service response breaks the contract")
)

var (
	QualityFlags = []string{"too_dark", "too_bright", "blurry", "low_resolution", "no_face", "multiple_faces", "face_too_small", "color_cast"}
	Seasons      = []string{"spring", "summer", "autumn", "winter"}
	contentTypes = map[string]string{"jpeg": "image/jpeg", "png": "image/png"}
	hexColor     = regexp.MustCompile(`^#[0-9a-f]{6}$`)
)

type Image struct {
	Format string
	Data   []byte
}

type Quality struct {
	Usable bool     `json:"usable"`
	Flags  []string `json:"flags"`
}

type Estimate struct {
	ModelVersion    string   `json:"modelVersion"`
	Quality         Quality  `json:"quality"`
	SuggestedColors []string `json:"suggestedColors"`
	Season          *string  `json:"season"`
	Uncertainty     float64  `json:"uncertainty"`
}

type Estimator interface {
	Estimate(ctx context.Context, img Image) (Estimate, error)
}

type Client struct {
	endpoint string
	http     *http.Client
}

func NewClient(baseURL string, timeout time.Duration) (*Client, error) {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil, ErrNotConfigured
	}
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("palette: service address must be an http or https URL without credentials, query or fragment")
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &Client{
		endpoint: strings.TrimRight(u.String(), "/") + EstimatePath,
		http: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (c *Client) Estimate(ctx context.Context, img Image) (Estimate, error) {
	contentType, ok := contentTypes[img.Format]
	if !ok || len(img.Data) == 0 {
		return Estimate{}, errors.New("palette: image must be a non-empty jpeg or png")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(img.Data))
	if err != nil {
		return Estimate{}, fmt.Errorf("palette: build request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Estimate{}, ctxErr
		}
		return Estimate{}, ErrUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, MaxResponseBytes))
		return Estimate{}, fmt.Errorf("%w: status %d", ErrServiceFailed, resp.StatusCode)
	}
	return decode(resp.Body)
}

func decode(body io.Reader) (Estimate, error) {
	raw, err := io.ReadAll(io.LimitReader(body, MaxResponseBytes+1))
	if err != nil {
		return Estimate{}, ErrUnavailable
	}
	if len(raw) > MaxResponseBytes {
		return Estimate{}, fmt.Errorf("%w: response is too large", ErrBadResponse)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var e Estimate
	if err := dec.Decode(&e); err != nil {
		return Estimate{}, fmt.Errorf("%w: invalid json", ErrBadResponse)
	}
	if dec.More() {
		return Estimate{}, fmt.Errorf("%w: more than one json value", ErrBadResponse)
	}
	if problem := Validate(e); problem != "" {
		return Estimate{}, fmt.Errorf("%w: %s", ErrBadResponse, problem)
	}
	if e.Quality.Flags == nil {
		e.Quality.Flags = []string{}
	}
	if e.SuggestedColors == nil {
		e.SuggestedColors = []string{}
	}
	return e, nil
}

func Validate(e Estimate) string {
	switch {
	case strings.TrimSpace(e.ModelVersion) == "" || len(e.ModelVersion) > MaxModelVersionLen:
		return "modelVersion must be 1-64 characters"
	case e.Uncertainty < 0 || e.Uncertainty > 1:
		return "uncertainty must be between 0 and 1"
	case len(e.SuggestedColors) > MaxSuggestedColors:
		return fmt.Sprintf("at most %d suggestedColors", MaxSuggestedColors)
	case e.Season != nil && !contains(Seasons, *e.Season):
		return "season must be spring, summer, autumn, winter or null"
	case !e.Quality.Usable && (len(e.SuggestedColors) > 0 || e.Season != nil):
		return "an unusable photo must not have colors or a season"
	case !e.Quality.Usable && len(e.Quality.Flags) == 0:
		return "an unusable photo must name at least one quality flag"
	}
	seen := map[string]bool{}
	for _, f := range e.Quality.Flags {
		if !contains(QualityFlags, f) || seen[f] {
			return "quality flags must be known and unique"
		}
		seen[f] = true
	}
	seen = map[string]bool{}
	for _, c := range e.SuggestedColors {
		if !hexColor.MatchString(c) || seen[c] {
			return "suggestedColors must be unique lowercase #rrggbb values"
		}
		seen[c] = true
	}
	return ""
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
