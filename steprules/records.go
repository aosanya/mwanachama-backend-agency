package steprules

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/aosanya/mwanachama-backend-agency/importdoc"
	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
)

func StepKeepsRecord(s agencymodels.WorkItem) bool {
	return !s.Deleted && s.RowRecord == "" && StepTakesAnswers(s) && StepActorRoleID(s) != "" && s.FormName != "" && len(s.Questions) > 0
}

func stepRecordKey(workflowID, name string) string {
	return workflowID + "\x00" + strings.ToLower(strings.TrimSpace(name))
}

func StepRecordNames(steps []agencymodels.WorkItem) map[string]string {
	kept := make([]agencymodels.WorkItem, 0, len(steps))
	for _, s := range steps {
		if StepKeepsRecord(s) {
			kept = append(kept, s)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].Ordinality < kept[j].Ordinality })
	seen := map[string]int{}
	names := make(map[string]string, len(kept))
	for _, s := range kept {
		if s.RecordCode != "" {
			names[s.ID] = importdoc.RecordNameOfCode(s.RecordCode, s.Title)
			continue
		}
		key := stepRecordKey(s.WorkflowID, s.Title)
		seen[key]++
		if seen[key] == 1 {
			names[s.ID] = s.Title
			continue
		}
		names[s.ID] = fmt.Sprintf("%s (%d)", s.Title, seen[key])
	}
	return names
}

func RecordIsOfStep(r agencymodels.Record, s agencymodels.WorkItem, name string) bool {
	if s.RecordCode != "" {
		if !importdoc.KeepableCode.MatchString(s.RecordCode) {
			return r.WorkflowID == s.WorkflowID && r.Code == s.RecordCode
		}
	}
	return stepRecordKey(r.WorkflowID, r.Name) == stepRecordKey(s.WorkflowID, name)
}

func RecordOfStep(records []agencymodels.Record, s agencymodels.WorkItem, name string) (agencymodels.Record, bool) {
	for _, r := range records {
		if !r.Deleted && RecordIsOfStep(r, s, name) {
			return r, true
		}
	}
	return agencymodels.Record{}, false
}

func RecordMatchesStep(r agencymodels.Record, s agencymodels.WorkItem) bool {
	return r.FormName == s.FormName && reflect.DeepEqual(r.Questions, s.Questions)
}

func RecordCodeAvailable(records []agencymodels.Record, s agencymodels.WorkItem) bool {
	if s.RecordCode == "" {
		return true
	}
	return importdoc.ValidRecordCode(s.RecordCode) && !slices.ContainsFunc(records, func(r agencymodels.Record) bool { return r.Code == s.RecordCode })
}
