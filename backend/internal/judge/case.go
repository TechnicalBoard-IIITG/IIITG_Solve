package judge

import (
	"errors"
	"iiitgsolve/backend/internal/problems"
)

type caseRequest struct {
	LanguageID int     `json:"language_id"`
	Source     []byte  `json:"source_code"`
	Input      []byte  `json:"stdin"`
	CPU        float64 `json:"cpu_time_limit"`
	Extra      float64 `json:"cpu_extra_time"`
	Wall       float64 `json:"wall_time_limit"`
	Memory     int     `json:"memory_limit"`
	Stack      int     `json:"stack_limit"`
	Processes  int     `json:"max_processes_and_or_threads"`
	File       int     `json:"max_file_size"`
	Network    bool    `json:"enable_network"`
}

func prepare(p *problems.Package, index int, language, source string) (caseRequest, error) {
	if err := p.Check(); err != nil {
		return caseRequest{}, err
	}
	id, ok := map[string]int{"cpp": 54, "python": 71}[language]
	if !ok || index < 0 || index >= len(p.Cases) {
		return caseRequest{}, errors.New("invalid judge case")
	}
	if p.Interface == "function" {
		source += "\n" + p.Templates[language].Wrapper + "\n"
	}
	cpu := float64(p.Limits.TimeMS) / 1000
	// Allow one overflow byte for exact output-limit detection, in whole KiB.
	return caseRequest{LanguageID: id, Source: []byte(source), Input: []byte(p.Cases[index].Input),
		CPU: cpu, Wall: 2*cpu + 2, Memory: p.Limits.MemoryMiB * 1024, Stack: min(8192, p.Limits.MemoryMiB*1024),
		Processes: 32, File: p.Limits.OutputBytes/1024 + 1}, nil
}
