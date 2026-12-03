package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Client struct {
	endpoint, secret string
	http             *http.Client
}

func NewClient(endpoint, secret string) (*Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || secret == "" {
		return nil, errors.New("private HTTPS judge endpoint and token required")
	}
	return &Client{strings.TrimRight(endpoint, "/"), secret, &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

type Result struct {
	Status struct {
		ID int `json:"id"`
	} `json:"status"`
	Stdout     []byte `json:"stdout"`
	Memory     int    `json:"memory"`
	ExitSignal int    `json:"exit_signal"`
}

var badResponse = errors.New("judge request failed")
var tokenPattern = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

func (c *Client) request(ctx context.Context, method, path string, body []byte, status int, result any) error {
	r, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, bytes.NewReader(body))
	if err != nil {
		return badResponse
	}
	r.Header.Set("X-Auth-Token", c.secret)
	r.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(r)
	if err != nil {
		return badResponse
	}
	defer resp.Body.Close()
	if resp.StatusCode != status {
		return badResponse
	}
	const limit = 128 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, result) != nil {
		return badResponse
	}
	return nil
}
func (c *Client) create(ctx context.Context, body any) (string, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	var result struct{ Token string }
	err = c.request(ctx, "POST", "/submissions?base64_encoded=true&wait=false", data, http.StatusCreated, &result)
	if err != nil || !tokenPattern.MatchString(result.Token) {
		return "", badResponse
	}
	return result.Token, nil
}
func (c *Client) poll(ctx context.Context, token string) (Result, error) {
	var result Result
	if !tokenPattern.MatchString(token) {
		return result, badResponse
	}
	err := c.request(ctx, "GET", "/submissions/"+token+"?base64_encoded=true&fields=status,stdout,memory,exit_signal", nil, http.StatusOK, &result)
	return result, err
}
