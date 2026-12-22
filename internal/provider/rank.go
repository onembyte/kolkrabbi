package provider

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// KnownPrice reads one of the catalog's prices, in USD per token. ok is false
// when the value is not an amount: empty, or OpenRouter's -1, which it gives its
// routers because a request is billed at the price of the model it was routed
// to. Read as a number, -1 would be the cheapest price there is.
func KnownPrice(value string) (price float64, ok bool) {
	price, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(price) || math.IsInf(price, 0) || price < 0 {
		return 0, false
	}
	return price, true
}

// ModelIsFree reports whether a model costs nothing: the free router, an
// explicit :free variant, or a listed price of zero. openrouter/auto is not
// free. It bills at the price of whatever it picks.
func ModelIsFree(model ModelInfo) bool {
	if model.ID == DefaultModel || strings.HasSuffix(model.ID, ":free") {
		return true
	}
	prompt, promptKnown := KnownPrice(model.Pricing.Prompt)
	completion, completionKnown := KnownPrice(model.Pricing.Completion)
	return promptKnown && completionKnown && prompt == 0 && completion == 0
}

// CodingSuitability scores how oriented a model is toward software engineering.
func CodingSuitability(model ModelInfo) int {
	identity := strings.ToLower(model.ID + " " + model.Name)
	description := strings.ToLower(model.Description)
	score := 0
	for _, signal := range []struct {
		text   string
		weight int
	}{
		{"software engineering", 8},
		{"programming", 7},
		{"coding", 7},
		{"coder", 7},
		{"code", 5},
		{"terminal", 4},
		{"swe-bench", 4},
		{"agentic", 2},
	} {
		if strings.Contains(identity, signal.text) {
			score += signal.weight * 2
		}
		if strings.Contains(description, signal.text) {
			score += signal.weight
		}
	}
	return score
}

type rankedFreeCandidate struct {
	model       ModelInfo
	codingScore int
}

// RankFreeModels filters candidates to zero-cost, tool-capable models with at
// least 32k context, then ranks them by coding suitability, context length,
// and stable model ID. An empty result means the caller must use its verified
// openrouter/free fallback.
func RankFreeModels(models []ModelInfo) []string {
	var freeCandidates []rankedFreeCandidate
	for _, m := range models {
		if !ModelIsFree(m) || m.ContextLength < 32768 || !supportsTools(m) {
			continue
		}
		freeCandidates = append(freeCandidates, rankedFreeCandidate{
			model:       m,
			codingScore: CodingSuitability(m),
		})
	}

	sort.Slice(freeCandidates, func(i, j int) bool {
		a, b := freeCandidates[i], freeCandidates[j]
		if a.codingScore != b.codingScore {
			return a.codingScore > b.codingScore
		}
		if a.model.ContextLength != b.model.ContextLength {
			return a.model.ContextLength > b.model.ContextLength
		}
		return a.model.ID < b.model.ID
	})

	result := make([]string, len(freeCandidates))
	for i, c := range freeCandidates {
		result[i] = c.model.ID
	}
	return result
}

// SupportsTools reports whether a model can call tools.
//
// Exported for the engine's slot ranking (A33.4), which needs the same
// judgement this package already makes for free models — one opinion about what
// a usable model is, not two.
func SupportsTools(model ModelInfo) bool { return supportsTools(model) }

func supportsTools(model ModelInfo) bool {
	for _, parameter := range model.SupportedParameters {
		if strings.EqualFold(parameter, "tools") {
			return true
		}
	}
	return false
}
