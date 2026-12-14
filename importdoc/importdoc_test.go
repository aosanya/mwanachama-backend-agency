package importdoc_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	mwanachamaagency "github.com/aosanya/mwanachama-backend-agency"
	"github.com/aosanya/mwanachama-backend-agency/importdoc"
	"github.com/aosanya/mwanachama-backend-agency/models"
)

func managerWithDraft(t *testing.T) (mwanachamaagency.AgencyManager, string) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm.Open: %v", err)
	}
	s, err := mwanachamaagency.SpecFor("test")
	if err != nil {
		t.Fatalf("SpecFor: %v", err)
	}
	if err := mwanachamaagency.Provision(db, s); err != nil {
		t.Fatalf("Provision: %v", err)
	}
	mgr, err := mwanachamaagency.NewAgencyManager(db, s)
	if err != nil {
		t.Fatalf("NewAgencyManager: %v", err)
	}
	if _, err := mgr.CreateAgency(context.Background(), models.Agency{Name: "Harbour club"}); err != nil {
		t.Fatalf("CreateAgency: %v", err)
	}
	draft, err := importdoc.OpenDraft(context.Background(), mgr, "Imported")
	if err != nil {
		t.Fatalf("OpenDraft: %v", err)
	}
	return mgr, draft.ID
}

func TestCheckRefusesTwoRolesThatShareACode(t *testing.T) {
	in := importdoc.Request{Roles: []importdoc.Role{{ID: "r1", Code: "R-1", Name: "Keeper"}, {ID: "r2", Code: "R-1", Name: "Helper"}}}

	err := in.Check()

	var refusal importdoc.Refusal
	if !errors.As(err, &refusal) || !strings.Contains(err.Error(), `"R-1"`) {
		t.Fatalf("want a refusal naming the shared code, got %v", err)
	}
}

func TestCheckRefusesARecordCodeWithCapitalsAndSpaces(t *testing.T) {
	in := importdoc.Request{Records: []importdoc.Record{{Code: "Day Worked", Name: "Day worked"}}}

	err := in.Check()

	if err == nil || !strings.Contains(err.Error(), importdoc.RecordCodeRule()) {
		t.Fatalf("want the record code rule in the refusal, got %v", err)
	}
}

func TestCheckAcceptsADocumentWhoseReferencesAllResolve(t *testing.T) {
	in := importdoc.Request{
		Roles:      []importdoc.Role{{ID: "r1", Code: "keeper", Name: "Keeper"}},
		Goals:      []importdoc.Goal{{ID: "g1", Code: "G-1", Title: "Open on time"}},
		Objectives: []importdoc.Objective{{ID: "o1", Code: "O-1", GoalID: "g1", Title: "Unlock the gate"}},
	}

	if err := in.Check(); err != nil {
		t.Fatalf("want no refusal, got %v", err)
	}
}

func TestApplyWritesTheSectionsAndCountsThem(t *testing.T) {
	mgr, draftID := managerWithDraft(t)
	im := importdoc.New(mgr, draftID)

	im.Apply(context.Background(), importdoc.Request{
		Roles:      []importdoc.Role{{ID: "r1", Name: "Keeper"}},
		Goals:      []importdoc.Goal{{ID: "g1", Title: "Open on time"}},
		Objectives: []importdoc.Objective{{ID: "o1", GoalID: "g1", Title: "Unlock the gate"}},
	})

	got := im.Result()
	if len(got.Errors) != 0 || got.Created["roles"] != 1 || got.Created["goals"] != 1 || got.Created["objectives"] != 1 {
		t.Fatalf("want one role, goal and objective and no errors, got %+v", got)
	}
	if got.DraftID != draftID {
		t.Fatalf("the result names draft %q, want %q", got.DraftID, draftID)
	}
}

func TestApplyReportsAnObjectiveWhoseGoalIsUnknownAndKeepsGoing(t *testing.T) {
	mgr, draftID := managerWithDraft(t)
	im := importdoc.New(mgr, draftID)

	im.Apply(context.Background(), importdoc.Request{
		Goals:      []importdoc.Goal{{ID: "g1", Title: "Open on time"}},
		Objectives: []importdoc.Objective{{ID: "o1", GoalID: "gone", Title: "Lost"}, {ID: "o2", GoalID: "g1", Title: "Kept"}},
	})

	got := im.Result()
	if len(got.Errors) != 1 || !strings.Contains(got.Errors[0], `unknown goal "gone"`) || got.Created["objectives"] != 1 {
		t.Fatalf("want one error and the second objective written, got %+v", got)
	}
}

func TestResolveRoleFindsTheRoleByItsFileIDOrCode(t *testing.T) {
	mgr, draftID := managerWithDraft(t)
	im := importdoc.New(mgr, draftID)
	im.Apply(context.Background(), importdoc.Request{Roles: []importdoc.Role{{ID: "r1", Code: "keeper", Name: "Keeper"}}})

	byID, okID := im.ResolveRole("r1")
	byCode, okCode := im.ResolveRole("keeper")

	if !okID || !okCode || byID == "" || byID != byCode {
		t.Fatalf("want one created id for both references, got %q %v and %q %v", byID, okID, byCode, okCode)
	}
}

func TestPartsOfRecordPermissionSplitsRecordActionAndField(t *testing.T) {
	code := mwanachamaagency.RecordPermissionCode("tender", models.RowActionAdd, "price")

	parts := importdoc.PartsOfRecordPermission(code)

	if !importdoc.IsRecordPermissionCode(code) || parts.Record != "tender" || parts.Action != models.RowActionAdd || parts.Field != "price" || parts.Fields != 1 {
		t.Fatalf("got %+v", parts)
	}
}

func TestEntityCountAddsTheSections(t *testing.T) {
	in := importdoc.Request{Roles: make([]importdoc.Role, 2), Goals: make([]importdoc.Goal, 3), Records: make([]importdoc.Record, 4)}

	if got := in.EntityCount(); got != 9 {
		t.Fatalf("entity count is %d, want 9", got)
	}
}
