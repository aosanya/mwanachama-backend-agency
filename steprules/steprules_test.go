package steprules

import (
	"testing"

	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
)

func TestAnswersAreFoundByKeyThenPrompt(t *testing.T) {
	q := agencymodels.StepQuestion{Key: "colour", Code: "c1", Prompt: "Which colour?"}
	if got := AnswerOf(map[string]string{"colour": "red", "Which colour?": "blue"}, q); got != "red" {
		t.Fatalf("key must win, got %q", got)
	}
	if got := AnswerOf(map[string]string{"Which colour?": "blue"}, q); got != "blue" {
		t.Fatalf("prompt is the fallback, got %q", got)
	}
	if got := GivenAnswerOf(map[string]string{"c1": "green"}, q); got != "green" {
		t.Fatalf("code is read when given, got %q", got)
	}
	if got := AnswerOf(map[string]string{"c1": "green"}, q); got != "" {
		t.Fatalf("code is not read by AnswerOf, got %q", got)
	}
}

func TestQuestionNamedPrefersKeyThenCodeThenPrompt(t *testing.T) {
	qs := []agencymodels.StepQuestion{
		{Key: "a", Code: "x", Prompt: "p1"},
		{Key: "b", Code: "a", Prompt: "a"},
	}
	if q, ok := QuestionNamed(qs, "a"); !ok || q.Key != "a" {
		t.Fatalf("key first, got %+v", q)
	}
	if q, ok := QuestionNamed(qs, "x"); !ok || q.Key != "a" {
		t.Fatalf("code second, got %+v", q)
	}
	if _, ok := QuestionNamed(qs, "none"); ok {
		t.Fatal("an unknown name must not match")
	}
}

func TestRuleHoldsByOperator(t *testing.T) {
	cases := []struct {
		op     agencymodels.RouteOperator
		answer string
		value  string
		want   bool
	}{
		{agencymodels.RouteIs, " Red ", "red", true},
		{agencymodels.RouteIsNot, "red", "red", false},
		{agencymodels.RouteContains, "light red", "red", true},
		{agencymodels.RouteMoreThan, "10", "9", true},
		{agencymodels.RouteLessThan, "10", "9", false},
		{agencymodels.RouteMoreThan, "ten", "9", false},
		{RouteOnOrBefore, "2027-03-01", "2027-03-01", true},
		{RouteOnOrBefore, "2027-03-02", "2027-03-01", false},
		{RouteOnOrAfter, "2027-03-02", "2027-03-01", true},
		{RouteOnOrAfter, "soon", "2027-03-01", false},
	}
	for _, c := range cases {
		rule := agencymodels.RouteRule{Operator: c.op, Value: c.value}
		if got := RuleHolds(rule, c.answer); got != c.want {
			t.Errorf("%s %q %q: got %v", c.op, c.answer, c.value, got)
		}
	}
}

func TestChosenByRouteReadsMatchAllAndAny(t *testing.T) {
	qs := []agencymodels.StepQuestion{{Key: "size", Prompt: "Size"}, {Key: "tone", Prompt: "Tone"}}
	rules := []agencymodels.RouteRule{
		{Question: "size", Operator: agencymodels.RouteIs, Value: "big"},
		{Question: "tone", Operator: agencymodels.RouteIs, Value: "dark"},
	}
	all := agencymodels.WorkItem{Routes: []agencymodels.StepRoute{{GoToStep: "s2", Rules: rules}}}
	any := agencymodels.WorkItem{Routes: []agencymodels.StepRoute{{GoToStep: "s3", Rules: rules, Match: agencymodels.RouteMatchAny}}}
	answers := map[string]string{"size": "big", "tone": "light"}
	if got := ChosenByRoute(all, qs, answers); got != "" {
		t.Fatalf("all must fail when one rule fails, got %q", got)
	}
	if got := ChosenByRoute(any, qs, answers); got != "s3" {
		t.Fatalf("any must pass when one rule holds, got %q", got)
	}
	empty := agencymodels.WorkItem{Routes: []agencymodels.StepRoute{{GoToStep: "s4"}}}
	if got := ChosenByRoute(empty, qs, answers); got != "" {
		t.Fatalf("a route with no rules never matches, got %q", got)
	}
}

func TestMultiSelectChoicesAreTrimmedAndLowered(t *testing.T) {
	got := MultiSelectChoices("Red;  Blue ;GREEN")
	want := []string{"red", "blue", "green"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v", got)
		}
	}
	if !IsWrittenDay(" 2027-03-01 ") || IsWrittenDay("1 March") {
		t.Fatal("a written day is year-month-day")
	}
}

func TestStepRecordsAreNamedOncePerTitle(t *testing.T) {
	fill := func(id, title string, order int) agencymodels.WorkItem {
		return agencymodels.WorkItem{
			ID: id, Title: title, WorkflowID: "w1", Ordinality: order,
			Kind: agencymodels.StepKindFillForm, RoleID: "r1", FormName: "Form",
			Questions: []agencymodels.StepQuestion{{Prompt: "Q"}},
		}
	}
	steps := []agencymodels.WorkItem{fill("b", "Intake", 2), fill("a", "Intake", 1), {ID: "c", Title: "Skip"}}
	names := StepRecordNames(steps)
	if names["a"] != "Intake" || names["b"] != "Intake (2)" {
		t.Fatalf("got %v", names)
	}
	if _, kept := names["c"]; kept {
		t.Fatal("a step that takes no answers keeps no record")
	}
	records := []agencymodels.Record{{WorkflowID: "w1", Name: "intake"}}
	if _, ok := RecordOfStep(records, steps[1], names["a"]); !ok {
		t.Fatal("a record is found by its workflow and name, case ignored")
	}
	if RecordMatchesStep(records[0], steps[1]) {
		t.Fatal("a record without the step's form does not match")
	}
	if !routesToHas(RoutesTo([]agencymodels.WorkItem{{Kind: agencymodels.StepKindRoute, SentStepID: "s", Routes: []agencymodels.StepRoute{{GoToStep: "x"}}}}), "x") {
		t.Fatal("a route step lists the step it goes to")
	}
}

func routesToHas(m map[string][]agencymodels.WorkItem, step string) bool {
	return len(m[step]) == 1
}
