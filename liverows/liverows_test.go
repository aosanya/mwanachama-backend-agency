package liverows

import (
	"context"
	"errors"
	"strings"
	"testing"

	mwanachamaagency "github.com/aosanya/mwanachama-backend-agency"
	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
)

func shelfRecord() agencymodels.Record {
	return agencymodels.Record{Name: "Loans", Questions: []agencymodels.StepQuestion{
		{Key: "title", Prompt: "Title", AnswerType: agencymodels.AnswerFreeText},
		{Key: "copies", Prompt: "Copies", AnswerType: agencymodels.AnswerNumber},
		{Key: "due", Prompt: "Due", AnswerType: agencymodels.AnswerDate},
		{Key: "tags", Prompt: "Tags", AnswerType: agencymodels.AnswerMultiSelect},
		{Key: "borrower", Prompt: "Borrower", AnswerType: agencymodels.AnswerSingleChoice, OptionsFrom: "people"},
		{Key: "shelf", Prompt: "Shelf", AnswerType: agencymodels.AnswerSingleChoice, OptionsFrom: "assets"},
	}}
}

func TestConstraintsRefuseWhatTheQuestionCannotAnswer(t *testing.T) {
	cases := map[string]Condition{
		"which is not a question of Loans": {Question: "Colour", Operator: "is", Value: "x"},
		"which is not one of":              {Question: "Title", Operator: "near", Value: "x"},
		"has no value":                     {Question: "Title", Operator: "is", Value: " "},
		"which does not hold a number":     {Question: "Title", Operator: "more_than", Value: "3"},
		"which does not hold a day":        {Question: "Title", Operator: "on_or_before", Value: "2027-03-01"},
		"which is not a number":            {Question: "Copies", Operator: "less_than", Value: "many"},
		"which is not a day written as":    {Question: "Due", Operator: "on_or_after", Value: "March"},
		"and so is not one option":         {Question: "Tags", Operator: "contains", Value: "a;b"},
		"has a value longer than 200":      {Question: "Title", Operator: "is", Value: strings.Repeat("x", 201)},
	}
	for want, c := range cases {
		_, err := Constraints(shelfRecord(), []Condition{c})
		var bad BadRowError
		if !errors.As(err, &bad) || !strings.Contains(err.Error(), want) || !strings.HasPrefix(err.Error(), "condition 1 ") {
			t.Errorf("%v: got %v", c, err)
		}
	}
	many := make([]Condition, MaxWhereConditions+1)
	if _, err := Constraints(shelfRecord(), many); err == nil || !strings.Contains(err.Error(), "at most 20") {
		t.Errorf("too many conditions: %v", err)
	}
}

func TestMeetsAppliesEveryConstraint(t *testing.T) {
	row := agencymodels.RecordRow{Answers: map[string]string{"title": "Dune", "copies": "4", "due": "2027-03-01", "tags": "Sci-fi; Classic"}}
	hold := func(where ...Condition) bool {
		cs, err := Constraints(shelfRecord(), where)
		if err != nil {
			t.Fatal(err)
		}
		return Meets(row, cs)
	}
	if !hold(Condition{"TITLE", "contains", "un"}, Condition{"Copies", "more_than", "3"}, Condition{"Due", "on_or_before", "2027-03-01"}) {
		t.Error("every condition holds")
	}
	if hold(Condition{"Title", "is", "Dune"}, Condition{"Copies", "less_than", "3"}) {
		t.Error("one failing condition fails the row")
	}
	if !hold(Condition{"Tags", "is", "classic"}) || hold(Condition{"Tags", "is", "class"}) {
		t.Error("a multi-select matches whole options only")
	}
	if !hold(Condition{"Tags", "is_not", "horror"}) || hold(Condition{"Tags", "is_not", "sci-fi"}) {
		t.Error("is_not on a multi-select means the option is absent")
	}
}

func TestEchoedCutsLongText(t *testing.T) {
	if got := Echoed("short"); got != `"short"` {
		t.Error(got)
	}
	if got := Echoed(strings.Repeat("x", 50)); !strings.HasSuffix(got, "(cut)") {
		t.Error(got)
	}
}

func TestRowNamesFindsThePersonPickedOnly(t *testing.T) {
	rec := shelfRecord()
	row := agencymodels.RecordRow{Answers: map[string]string{"borrower": "p1", "shelf": "a1"}}
	if !RowNames(rec, row, "p1") || RowNames(rec, row, "a1") {
		t.Error("only a person-picked question names a person")
	}
	if !PicksAnAsset(rec.Questions[5]) || PicksAPerson(rec.Questions[5]) {
		t.Error("the assets list is not a list of people")
	}
}

type publications struct {
	mwanachamaagency.AgencyManager
	items []agencymodels.AgencyPublication
	asked mwanachamaagency.PublicationFilter
}

func (p *publications) ListPublications(_ context.Context, f mwanachamaagency.PublicationFilter) ([]agencymodels.AgencyPublication, error) {
	p.asked = f
	return p.items, nil
}

func TestLiveDraftIsTheNewestPublishedVersion(t *testing.T) {
	m := &publications{items: []agencymodels.AgencyPublication{
		{DraftID: "d1", Version: 1}, {DraftID: "d3", Version: 3}, {DraftID: "", Version: 9}, {DraftID: "d2", Version: 2},
	}}
	got, err := LiveDraftOf(context.Background(), m)
	if err != nil || got != "d3" || m.asked.Channel != agencymodels.DefaultChannel {
		t.Fatalf("got %q %v %+v", got, err, m.asked)
	}
	if _, err := LiveDraftOf(context.Background(), &publications{}); !errors.Is(err, ErrNoLiveVersion) {
		t.Fatalf("no publication means no live version, got %v", err)
	}
	all, _ := DraftsOfEveryPublication(context.Background(), &publications{items: []agencymodels.AgencyPublication{{DraftID: "a"}, {DraftID: "a"}, {DraftID: "b"}, {}}})
	if len(all) != 2 || all[0] != "a" || all[1] != "b" {
		t.Fatalf("each draft once in order, got %v", all)
	}
}

func TestDirectRowClosedBodyNamesTheWorkflow(t *testing.T) {
	e := DirectRowClosedError{Workflow: "Lend a book", WorkflowCode: "loans.add", Action: "add"}
	if e.Error() != "Use Lend a book to lend a book" || e.Body()["workflow_code"] != "loans.add" || e.Body()["action"] != "add" {
		t.Fatalf("%v %v", e, e.Body())
	}
}
