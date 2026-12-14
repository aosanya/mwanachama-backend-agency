package liverows

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	mwanachamaagency "github.com/aosanya/mwanachama-backend-agency"
	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
	"github.com/aosanya/mwanachama-backend-agency/steprules"
)

const assetsOptionsFrom = "assets"

var ErrNoLiveVersion = errors.New("this agency has no published version yet")

type DirectRowClosedError struct{ Workflow, WorkflowCode, Action string }

func (e DirectRowClosedError) Error() string {
	return "Use " + e.Workflow + " to " + strings.ToLower(e.Workflow)
}

func (e DirectRowClosedError) Body() map[string]string {
	return map[string]string{"error": e.Error(), "workflow": e.Workflow, "workflow_code": e.WorkflowCode, "action": e.Action}
}

func GeneratedWorkflowCode(record agencymodels.Record, action string) string {
	code := record.Code
	if code == "" {
		code = record.Identity()
	}
	return mwanachamaagency.RecordPermissionCode(code, action)
}

func DirectRowClosed(ctx context.Context, m mwanachamaagency.AgencyManager, draftID string, record agencymodels.Record, action string) error {
	code := GeneratedWorkflowCode(record, action)
	found, err := m.ListWorkflows(ctx, draftID, mwanachamaagency.WorkflowFilter{Code: code})
	if err != nil {
		return err
	}
	i := slices.IndexFunc(found, func(w agencymodels.Workflow) bool { return w.Code == code })
	if i < 0 {
		return fmt.Errorf("the generated workflow %s is not in the live version", code)
	}
	return DirectRowClosedError{Workflow: found[i].Name, WorkflowCode: code, Action: action}
}

func RecordKeptByStep(ctx context.Context, m mwanachamaagency.AgencyManager, draftID string, record agencymodels.Record) (bool, error) {
	if record.WorkflowID == "" {
		return false, nil
	}
	steps, err := m.ListWorkItems(ctx, draftID, mwanachamaagency.WorkItemFilter{})
	if err != nil {
		return false, err
	}
	names := steprules.StepRecordNames(steps)
	return slices.ContainsFunc(steps, func(s agencymodels.WorkItem) bool {
		return steprules.StepKeepsRecord(s) && steprules.RecordIsOfStep(record, s, names[s.ID])
	}), nil
}

func LiveDraftOf(ctx context.Context, m mwanachamaagency.AgencyManager) (string, error) {
	pubs, err := m.ListPublications(ctx, mwanachamaagency.PublicationFilter{Channel: agencymodels.DefaultChannel})
	if err != nil {
		return "", err
	}
	best := agencymodels.AgencyPublication{}
	for _, p := range pubs {
		if p.DraftID != "" && p.Version >= best.Version {
			best = p
		}
	}
	if best.DraftID == "" {
		return "", ErrNoLiveVersion
	}
	return best.DraftID, nil
}

func DraftsOfEveryPublication(ctx context.Context, m mwanachamaagency.AgencyManager) ([]string, error) {
	pubs, err := m.ListPublications(ctx, mwanachamaagency.PublicationFilter{})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range pubs {
		if p.DraftID != "" && !seen[p.DraftID] {
			seen[p.DraftID] = true
			out = append(out, p.DraftID)
		}
	}
	return out, nil
}

func LiveRecordByCode(ctx context.Context, m mwanachamaagency.AgencyManager, draftID, code string) (agencymodels.Record, error) {
	records, err := m.ListRecords(ctx, draftID, mwanachamaagency.RecordFilter{})
	if err != nil {
		return agencymodels.Record{}, err
	}
	for _, rec := range records {
		if rec.Key == code || strings.EqualFold(rec.Code, code) {
			return rec, nil
		}
	}
	return agencymodels.Record{}, mwanachamaagency.ErrRecordNotFound
}

func IsPickedFromAList(q agencymodels.StepQuestion) bool {
	return q.AnswerType == agencymodels.AnswerSingleChoice && q.OptionsFrom != ""
}

func PicksAnAsset(q agencymodels.StepQuestion) bool {
	return IsPickedFromAList(q) && strings.EqualFold(q.OptionsFrom, assetsOptionsFrom)
}

func PicksAPerson(q agencymodels.StepQuestion) bool {
	return IsPickedFromAList(q) && !PicksAnAsset(q)
}

func RowNames(record agencymodels.Record, row agencymodels.RecordRow, person string) bool {
	for _, q := range record.Questions {
		if PicksAPerson(q) && steprules.AnswerOf(row.Answers, q) == person {
			return true
		}
	}
	return false
}
