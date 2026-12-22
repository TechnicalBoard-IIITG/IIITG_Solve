package access

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxMockRunResponse = 8192

var (
	judgeUnavailable = errors.New("development judge unavailable")
	mockRunClient    = &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
)

func callMockRun(ctx context.Context, url string, body []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", judgeUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := mockRunClient.Do(req)
	if err != nil {
		return "", judgeUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", judgeUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxMockRunResponse+1))
	if err != nil || len(data) > maxMockRunResponse {
		return "", judgeUnavailable
	}
	var fixture struct {
		Status string `json:"status"`
		Stdout string `json:"stdout"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if err = dec.Decode(&fixture); err != nil || fixture.Status != "mock" {
		return "", judgeUnavailable
	}
	if err = dec.Decode(&struct{}{}); err != io.EOF {
		return "", judgeUnavailable
	}
	return fixture.Stdout, nil
}

type runInput struct {
	EventID  string  `json:"event_id"`
	Language string  `json:"language"`
	Source   string  `json:"source"`
	Example  *int    `json:"example"`
	Input    *string `json:"input"`
}

func (s Service) runCode(ctx context.Context, t []byte, in runInput) (any, error) {
	if !uuidPattern.MatchString(in.EventID) || strings.TrimSpace(in.Source) == "" || len(in.Source) > 65536 || (in.Input == nil) == (in.Example == nil) {
		return nil, invalid
	}
	if in.Input != nil && len(*in.Input) > 65536 {
		return nil, invalid
	}
	p, err := s.releasedProblem(ctx, t, in.EventID)
	if err != nil {
		return nil, err
	}
	if _, ok := p.Starters[in.Language]; !ok {
		return nil, invalid
	}
	var stdin string
	if in.Input != nil {
		stdin = *in.Input
	} else {
		if *in.Example < 0 || *in.Example >= len(p.Examples) {
			return nil, invalid
		}
		stdin = p.Examples[*in.Example].Input
	}
	body, err := json.Marshal(map[string]string{"language": in.Language, "source": in.Source, "stdin": stdin})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	stdout, err := callMockRun(ctx, s.MockRunURL, body)
	if err != nil {
		return nil, err
	}
	return map[string]any{"status": "mock", "stdout": stdout, "points": 0}, nil
}
