package steprules

import (
	"strconv"
	"strings"
	"time"

	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
)

const (
	RouteOnOrBefore agencymodels.RouteOperator = "on_or_before"
	RouteOnOrAfter  agencymodels.RouteOperator = "on_or_after"
)

const (
	WrittenDayLayout     = "2006-01-02"
	MultiSelectSeparator = ";"
	MultiSelectJoiner    = MultiSelectSeparator + " "
)

func MultiSelectChoices(answer string) []string {
	choices := strings.Split(answer, MultiSelectSeparator)
	for i, choice := range choices {
		choices[i] = strings.ToLower(strings.TrimSpace(choice))
	}
	return choices
}

func IsWrittenDay(text string) bool {
	_, err := time.Parse(WrittenDayLayout, strings.TrimSpace(text))
	return err == nil
}

func dayRuleHolds(operator agencymodels.RouteOperator, got, want string) bool {
	left, errLeft := time.Parse(WrittenDayLayout, got)
	right, errRight := time.Parse(WrittenDayLayout, want)
	if errLeft != nil || errRight != nil {
		return false
	}
	if operator == RouteOnOrBefore {
		return !left.After(right)
	}
	return !left.Before(right)
}

func StepActorRoleID(s agencymodels.WorkItem) string {
	if s.Kind == agencymodels.StepKindSendForm {
		return s.RecipientRoleID
	}
	return s.RoleID
}

func StepTakesAnswers(s agencymodels.WorkItem) bool {
	return s.Kind == agencymodels.StepKindFillForm || s.Kind == agencymodels.StepKindSendForm
}

func RoutesTo(steps []agencymodels.WorkItem) map[string][]agencymodels.WorkItem {
	out := map[string][]agencymodels.WorkItem{}
	for _, s := range steps {
		if s.Deleted || s.Kind != agencymodels.StepKindRoute || s.SentStepID == "" {
			continue
		}
		for _, r := range s.Routes {
			out[r.GoToStep] = append(out[r.GoToStep], s)
		}
	}
	return out
}

func ChosenByRoute(route agencymodels.WorkItem, questions []agencymodels.StepQuestion, answers map[string]string) string {
	for _, r := range route.Routes {
		if routeMatches(r, questions, answers) {
			return r.GoToStep
		}
	}
	return ""
}

func routeMatches(r agencymodels.StepRoute, questions []agencymodels.StepQuestion, answers map[string]string) bool {
	if len(r.Rules) == 0 {
		return false
	}
	for _, rule := range r.Rules {
		held := RuleHolds(rule, AnswerNamed(questions, answers, rule.Question))
		if r.Match == agencymodels.RouteMatchAny && held {
			return true
		}
		if r.Match != agencymodels.RouteMatchAny && !held {
			return false
		}
	}
	return r.Match != agencymodels.RouteMatchAny
}

func RuleHolds(rule agencymodels.RouteRule, answer string) bool {
	got, want := strings.ToLower(strings.TrimSpace(answer)), strings.ToLower(strings.TrimSpace(rule.Value))
	switch rule.Operator {
	case agencymodels.RouteIs:
		return got == want
	case agencymodels.RouteIsNot:
		return got != want
	case agencymodels.RouteContains:
		return strings.Contains(got, want)
	case RouteOnOrBefore, RouteOnOrAfter:
		return dayRuleHolds(rule.Operator, got, want)
	}
	left, errLeft := strconv.ParseFloat(got, 64)
	right, errRight := strconv.ParseFloat(want, 64)
	if errLeft != nil || errRight != nil {
		return false
	}
	if rule.Operator == agencymodels.RouteMoreThan {
		return left > right
	}
	return left < right
}
