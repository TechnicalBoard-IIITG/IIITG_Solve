package problems

type Report struct {
	Passed  bool   `json:"passed"`
	Checked int    `json:"checked"`
	Message string `json:"message"`
}
