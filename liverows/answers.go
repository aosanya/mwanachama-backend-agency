package liverows

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
	"github.com/aosanya/mwanachama-backend-agency/steprules"
)

type StepAnswer struct {
	Text   string
	Labels []string
	Listed bool
}

func (a *StepAnswer) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		*a = StepAnswer{Text: text}
		return nil
	}
	var labels []string
	if err := json.Unmarshal(data, &labels); err != nil {
		return errors.New("an answer is a string, or a list of strings for a multi-select question")
	}
	*a = StepAnswer{Labels: labels, Listed: true}
	return nil
}

func TextAnswers(answers map[string]string) map[string]StepAnswer {
	out := make(map[string]StepAnswer, len(answers))
	for prompt, text := range answers {
		out[prompt] = StepAnswer{Text: text}
	}
	return out
}

func ResolveStepAnswers(questions []agencymodels.StepQuestion, given map[string]StepAnswer) (map[string]string, error) {
	asked := make(map[string]agencymodels.StepQuestion, len(questions))
	for _, q := range questions {
		asked[q.Prompt] = q
	}
	out := make(map[string]string, len(given))
	for prompt, a := range given {
		q, known := asked[prompt]
		if a.Listed && (!known || q.AnswerType != agencymodels.AnswerMultiSelect) {
			return nil, BadRowError("only a multi-select question takes a list of answers: " + prompt)
		}
		if !known || q.AnswerType != agencymodels.AnswerMultiSelect {
			out[prompt] = a.Text
			continue
		}
		labels := a.Labels
		if !a.Listed {
			labels = SplitChosen(q, strings.TrimSpace(a.Text))
		}
		for _, label := range labels {
			if len(q.Options) > 0 && !slices.Contains(q.Options, label) {
				return nil, BadRowError("the answer to " + prompt + " is some of " + strings.Join(q.Options, ", ") + ", got " + label)
			}
		}
		out[prompt] = strings.Join(labels, steprules.MultiSelectJoiner)
	}
	return out, nil
}

func SplitChosen(q agencymodels.StepQuestion, text string) []string {
	if text == "" {
		return nil
	}
	if slices.Contains(q.Options, text) {
		return []string{text}
	}
	if !strings.Contains(text, steprules.MultiSelectSeparator) {
		return strings.Split(text, ", ")
	}
	labels := strings.Split(text, steprules.MultiSelectSeparator)
	for i, label := range labels {
		labels[i] = strings.TrimSpace(label)
	}
	return labels
}
