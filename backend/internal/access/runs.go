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

var judgeUnavailable = errors.New("development judge unavailable")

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
	req, err := http.NewRequestWithContext(ctx, "POST", s.MockRunURL, bytes.NewReader(body))
	if err != nil {
		return nil, judgeUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, judgeUnavailable
	}
	defer res.Body.Close()
	var fixture struct {
		Status string `json:"status"`
		Stdout string `json:"stdout"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 8192)).Decode(&fixture) != nil || fixture.Status != "mock" {
		return nil, judgeUnavailable
	}
	return map[string]any{"status": "mock", "stdout": fixture.Stdout, "points": 0}, nil
}
