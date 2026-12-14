package liverows

import (
	"encoding/json"
	"strings"
	"testing"

	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
)

func pickQuestions() []agencymodels.StepQuestion {
	return []agencymodels.StepQuestion{
		{Prompt: "Name", AnswerType: agencymodels.AnswerFreeText},
		{Prompt: "Topics", AnswerType: agencymodels.AnswerMultiSelect, Options: []string{"Maps", "Tides", "Stars, large"}},
	}
}

func TestAnswerReadsAStringOrAList(t *testing.T) {
	var got map[string]StepAnswer
	if err := json.Unmarshal([]byte(`{"a":"one","b":["x","y"]}`), &got); err != nil {
		t.Fatal(err)
	}
	if got["a"].Text != "one" || got["a"].Listed || !got["b"].Listed || len(got["b"].Labels) != 2 {
		t.Fatalf("%+v", got)
	}
	if err := json.Unmarshal([]byte(`{"a":3}`), &got); err == nil {
		t.Fatal("a number is not an answer")
	}
}

func TestMultiSelectAnswersAreCheckedAgainstOptionsAndJoined(t *testing.T) {
	ok, err := ResolveStepAnswers(pickQuestions(), map[string]StepAnswer{"Topics": {Labels: []string{"Maps", "Tides"}, Listed: true}, "Name": {Text: "Ada"}})
	if err != nil || ok["Topics"] != "Maps; Tides" || ok["Name"] != "Ada" {
		t.Fatalf("%v %v", ok, err)
	}
	text, err := ResolveStepAnswers(pickQuestions(), map[string]StepAnswer{"Topics": {Text: "Maps; Tides"}})
	if err != nil || text["Topics"] != "Maps; Tides" {
		t.Fatalf("%v %v", text, err)
	}
	whole, _ := ResolveStepAnswers(pickQuestions(), map[string]StepAnswer{"Topics": {Text: "Stars, large"}})
	if whole["Topics"] != "Stars, large" {
		t.Fatalf("an option holding a comma is one option, got %v", whole)
	}
	if _, err := ResolveStepAnswers(pickQuestions(), map[string]StepAnswer{"Topics": {Text: "Clouds"}}); err == nil || !strings.Contains(err.Error(), "got Clouds") {
		t.Fatalf("an unknown option is refused, got %v", err)
	}
	if _, err := ResolveStepAnswers(pickQuestions(), map[string]StepAnswer{"Name": {Labels: []string{"a"}, Listed: true}}); err == nil {
		t.Fatal("a list for a text question is refused")
	}
	if got := TextAnswers(map[string]string{"k": "v"}); got["k"].Text != "v" {
		t.Fatal("text answers wrap plain text")
	}
}
