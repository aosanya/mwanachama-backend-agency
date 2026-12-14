package liverows

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
	"github.com/aosanya/mwanachama-backend-agency/steprules"
)

const (
	MaxWhereConditions      = 20
	MaxConditionValueLength = 200
	echoedLength            = 40
)

type Condition struct {
	Question string `json:"question"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

type Constraint struct {
	Question agencymodels.StepQuestion
	Rule     agencymodels.RouteRule
	Option   string
}

type BadRowError string

func (e BadRowError) Error() string { return string(e) }

var whereOperators = []agencymodels.RouteOperator{
	agencymodels.RouteIs, agencymodels.RouteIsNot, agencymodels.RouteContains,
	agencymodels.RouteMoreThan, agencymodels.RouteLessThan, steprules.RouteOnOrBefore, steprules.RouteOnOrAfter,
}

func (c Constraint) HoldsOptions() bool {
	if c.Question.AnswerType != agencymodels.AnswerMultiSelect {
		return false
	}
	return c.Rule.Operator == agencymodels.RouteIs || c.Rule.Operator == agencymodels.RouteIsNot || c.Rule.Operator == agencymodels.RouteContains
}

func Echoed(text string) string {
	runes := []rune(text)
	if len(runes) <= echoedLength {
		return strconv.Quote(text)
	}
	return strconv.Quote(string(runes[:echoedLength])) + " (cut)"
}

func QuestionOfRecord(record agencymodels.Record, prompt string) (agencymodels.StepQuestion, bool) {
	prompt = strings.TrimSpace(prompt)
	if q, found := steprules.QuestionNamed(record.Questions, prompt); found {
		return q, true
	}
	for _, q := range record.Questions {
		if strings.EqualFold(q.Prompt, prompt) {
			return q, true
		}
	}
	return agencymodels.StepQuestion{}, false
}

func RefusedCondition(number int, reason string) error {
	return BadRowError("condition " + strconv.Itoa(number) + " " + reason)
}

func Constraints(record agencymodels.Record, where []Condition) ([]Constraint, error) {
	if len(where) > MaxWhereConditions {
		return nil, BadRowError("where holds at most " + strconv.Itoa(MaxWhereConditions) + " conditions, got " + strconv.Itoa(len(where)))
	}
	out := make([]Constraint, 0, len(where))
	for i, c := range where {
		n := i + 1
		q, ok := QuestionOfRecord(record, c.Question)
		if !ok {
			return nil, RefusedCondition(n, "names "+Echoed(c.Question)+", which is not a question of "+record.Name)
		}
		operator := agencymodels.RouteOperator(strings.ToLower(strings.TrimSpace(c.Operator)))
		if !slices.Contains(whereOperators, operator) {
			return nil, RefusedCondition(n, "has operator "+Echoed(c.Operator)+", which is not one of "+joinedOperators())
		}
		value := strings.TrimSpace(c.Value)
		if value == "" {
			return nil, RefusedCondition(n, "has no value")
		}
		if utf8.RuneCountInString(value) > MaxConditionValueLength {
			return nil, RefusedCondition(n, "has a value longer than "+strconv.Itoa(MaxConditionValueLength)+" characters")
		}
		constraint := Constraint{Question: q, Rule: agencymodels.RouteRule{Question: q.Prompt, Operator: operator, Value: value}}
		if reason := constraint.unreadable(); reason != "" {
			return nil, RefusedCondition(n, reason)
		}
		constraint.Option = strings.ToLower(value)
		out = append(out, constraint)
	}
	return out, nil
}

func (c Constraint) unreadable() string {
	q, operator, value := c.Question, c.Rule.Operator, c.Rule.Value
	isDay := operator == steprules.RouteOnOrBefore || operator == steprules.RouteOnOrAfter
	switch {
	case operator.Numeric() && q.AnswerType != agencymodels.AnswerNumber && q.AnswerType != agencymodels.AnswerCurrency:
		return "uses " + string(operator) + " on " + Echoed(q.Prompt) + ", which does not hold a number"
	case isDay && q.AnswerType != agencymodels.AnswerDate:
		return "uses " + string(operator) + " on " + Echoed(q.Prompt) + ", which does not hold a day"
	}
	if _, err := strconv.ParseFloat(value, 64); operator.Numeric() && err != nil {
		return "compares with " + Echoed(value) + ", which is not a number"
	}
	if isDay && !steprules.IsWrittenDay(value) {
		return "compares with " + Echoed(value) + ", which is not a day written as " + steprules.WrittenDayLayout
	}
	if c.HoldsOptions() && strings.Contains(value, steprules.MultiSelectSeparator) {
		return "compares " + Echoed(q.Prompt) + " with " + Echoed(value) + ", which holds " + strconv.Quote(steprules.MultiSelectSeparator) + " and so is not one option"
	}
	return ""
}

func joinedOperators() string {
	names := make([]string, len(whereOperators))
	for i, o := range whereOperators {
		names[i] = string(o)
	}
	return strings.Join(names, ", ")
}

func Meets(row agencymodels.RecordRow, constraints []Constraint) bool {
	held := map[string][]string{}
	for _, c := range constraints {
		answer := steprules.AnswerOf(row.Answers, c.Question)
		if !c.HoldsOptions() {
			if !steprules.RuleHolds(c.Rule, answer) {
				return false
			}
			continue
		}
		choices, parsed := held[steprules.FieldIdentity(c.Question)]
		if !parsed {
			choices = steprules.MultiSelectChoices(answer)
			held[steprules.FieldIdentity(c.Question)] = choices
		}
		if slices.Contains(choices, c.Option) == (c.Rule.Operator == agencymodels.RouteIsNot) {
			return false
		}
	}
	return true
}
