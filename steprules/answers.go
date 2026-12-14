package steprules

import agencymodels "github.com/aosanya/mwanachama-backend-agency/models"

func FieldIdentity(q agencymodels.StepQuestion) string {
	if q.Key != "" {
		return q.Key
	}
	return q.Prompt
}

func AnswerOf(answers map[string]string, q agencymodels.StepQuestion) string {
	if q.Key != "" {
		if text, stored := answers[q.Key]; stored {
			return text
		}
	}
	return answers[q.Prompt]
}

func GivenAnswerOf(answers map[string]string, q agencymodels.StepQuestion) string {
	if q.Key != "" {
		if text, given := answers[q.Key]; given {
			return text
		}
	}
	if q.Code != "" {
		if text, given := answers[q.Code]; given {
			return text
		}
	}
	return answers[q.Prompt]
}

func QuestionNamed(questions []agencymodels.StepQuestion, name string) (agencymodels.StepQuestion, bool) {
	for _, q := range questions {
		if q.Key != "" && q.Key == name {
			return q, true
		}
	}
	for _, q := range questions {
		if q.Code != "" && q.Code == name {
			return q, true
		}
	}
	for _, q := range questions {
		if q.Prompt == name {
			return q, true
		}
	}
	return agencymodels.StepQuestion{}, false
}

func AnswerNamed(questions []agencymodels.StepQuestion, answers map[string]string, name string) string {
	if q, found := QuestionNamed(questions, name); found {
		return AnswerOf(answers, q)
	}
	return answers[name]
}
