package stylist

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const maxPhotoBytes = 1 << 20
const MaxRequestBytes = (maxPhotoBytes+2)/3*4 + (64 << 10)

func ValidPhoto(encoded string) bool {
	if len(encoded) > base64.StdEncoding.EncodedLen(maxPhotoBytes) {
		return false
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) > maxPhotoBytes {
		return false
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > 1200 || config.Height > 1200 {
		return false
	}
	_, err = jpeg.Decode(bytes.NewReader(data))
	return err == nil
}

var errUnavailable = errors.New("stylist service is unavailable")

type Client struct {
	endpoint string
	origin   string
	http     *http.Client
}

func NewClient(baseURL string) Client {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Client{}
	}
	return Client{
		endpoint: u.JoinPath("chat").String(),
		origin:   u.Scheme + "://" + u.Host,
		http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Message  string    `json:"message"`
	Image    string    `json:"image"`
	Kind     string    `json:"kind"`
	Profile  string    `json:"profile"`
	Language string    `json:"language"`
	History  []Message `json:"history"`
}

func (c Client) Stream(ctx context.Context, input Request) (io.ReadCloser, error) {
	if c.http == nil {
		return nil, errUnavailable
	}
	if input.Image != "" && input.Kind == "" {
		input.Kind = "outfit"
	}
	if input.Language == "" {
		input.Language = "en"
	}
	body, err := json.Marshal(struct {
		Messages []Message `json:"messages"`
		Profile  string    `json:"profile"`
		Language string    `json:"language"`
		Image    string    `json:"image,omitempty"`
		Kind     string    `json:"kind,omitempty"`
	}{Messages: append(input.History, Message{Role: "user", Content: input.Message}), Language: input.Language, Profile: input.Profile, Image: input.Image, Kind: input.Kind})
	if err != nil {
		return nil, errUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, errUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.origin)
	response, err := c.http.Do(req)
	if err != nil {
		return nil, errUnavailable
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, errUnavailable
	}
	return response.Body, nil
}
