package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
)

type Example struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}
type Model struct {
	Docs   map[string]int
	Counts map[string]map[string]int
	Total  map[string]int
	Vocab  map[string]bool
	N      int
}

var word = regexp.MustCompile(`[a-z0-9]+`)

func train(rows []Example) (Model, error) {
	m := Model{map[string]int{}, map[string]map[string]int{}, map[string]int{}, map[string]bool{}, len(rows)}
	if len(rows) == 0 {
		return m, fmt.Errorf("empty training set")
	}
	for _, r := range rows {
		if strings.TrimSpace(r.Label) == "" {
			return m, fmt.Errorf("label required")
		}
		m.Docs[r.Label]++
		if m.Counts[r.Label] == nil {
			m.Counts[r.Label] = map[string]int{}
		}
		for _, t := range word.FindAllString(strings.ToLower(r.Text), -1) {
			m.Counts[r.Label][t]++
			m.Total[r.Label]++
			m.Vocab[t] = true
		}
	}
	return m, nil
}
func classify(m Model, text string) map[string]float64 {
	out := map[string]float64{}
	v := len(m.Vocab)
	if v == 0 {
		v = 1
	}
	for label, n := range m.Docs {
		score := math.Log(float64(n) / float64(m.N))
		for _, t := range word.FindAllString(strings.ToLower(text), -1) {
			if m.Vocab[t] {
				score += math.Log(float64(m.Counts[label][t]+1) / float64(m.Total[label]+v))
			}
		}
		out[label] = score
	}
	return out
}
func best(scores map[string]float64) string {
	winner := ""
	for label, score := range scores {
		if winner == "" || score > scores[winner] || score == scores[winner] && label < winner {
			winner = label
		}
	}
	return winner
}
func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: mail-lab training.json 'message text'")
		os.Exit(2)
	}
	b, e := os.ReadFile(os.Args[1])
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	var rows []Example
	if e = json.Unmarshal(b, &rows); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	m, e := train(rows)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	scores := classify(m, os.Args[2])
	result := map[string]any{"prediction": best(scores), "log_scores": scores, "training_examples": m.N, "vocabulary": len(m.Vocab), "method": "multinomial naive Bayes, Laplace smoothing; scores are not calibrated probabilities"}
	output, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(output))
}
