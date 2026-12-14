package importdoc

import (
	"context"
	"fmt"

	mwanachamaagency "github.com/aosanya/mwanachama-backend-agency"
	"github.com/aosanya/mwanachama-backend-agency/models"
)

func (im *Importer) recordRefs(rc Record) (models.Record, error) {
	workflowID, ok := im.workflows.resolve(rc.WorkflowID)
	if !ok {
		return models.Record{}, fmt.Errorf("unknown workflow %q", rc.WorkflowID)
	}
	record := models.Record{DraftID: im.draftID, WorkflowID: workflowID}
	var err error
	record.Name = rc.Name
	record.FormName = rc.FormName
	record.ItemName = rc.ItemName
	record.Questions = rc.Questions
	for _, ref := range []struct {
		what string
		from string
		to   *string
	}{
		{"add stand-in workflow", rc.AddReplacedBy, &record.AddReplacedBy},
		{"edit stand-in workflow", rc.EditReplacedBy, &record.EditReplacedBy},
		{"delete stand-in workflow", rc.DeleteReplacedBy, &record.DeleteReplacedBy},
	} {
		if *ref.to, err = im.standInCode(ref.what, ref.from); err != nil {
			return models.Record{}, err
		}
	}
	return record, nil
}

func (im *Importer) applyRecords(ctx context.Context, in Request) {
	for _, rc := range in.Records {
		record, err := im.recordRefs(rc)
		if err != nil {
			im.Fail("record %q: %v", rc.Name, err)
			continue
		}
		record.Code = ReadableCodeOf(rc.Code)
		created, err := im.mgr.CreateRecord(ctx, record)
		if err != nil {
			im.Fail("record %q: %v", rc.Name, err)
			continue
		}
		im.recordCodes.add(rc.ID, rc.Code, created.Identity())
		im.readableCodes.add(rc.ID, rc.Code, created.Code)
		im.noteProposedFieldCodes(rc.Questions, created)
		im.Counted("records")
	}
}

func (im *Importer) applyStepRecords(ctx context.Context, in Request) {
	for _, wi := range in.stepsDerivingARecord() {
		workflowID, ok := im.workflows.resolve(wi.WorkflowID)
		if !ok {
			im.Fail("work item %q: unknown workflow %q", wi.Title, wi.WorkflowID)
			continue
		}
		roleID, ok := im.roles.resolve(wi.RoleID)
		if !ok {
			im.Fail("work item %q: unknown role %q", wi.Title, wi.RoleID)
			continue
		}
		if _, taken := im.recordCodes[wi.RecordCode]; taken || !ValidRecordCode(wi.RecordCode) {
			im.Fail("work item %q: the record code %q cannot be kept; %s", wi.Title, wi.RecordCode, RecordCodeRule())
			continue
		}
		created, err := im.mgr.CreateRecord(ctx, models.Record{DraftID: im.draftID, Code: ReadableCodeOf(wi.RecordCode),
			WorkflowID: workflowID,
			Name:       RecordNameOfCode(wi.RecordCode, wi.Title),
			FormName:   wi.FormName,
			Questions:  wi.Questions,
		})
		if err != nil {
			im.Fail("work item %q record %q: %v", wi.Title, wi.RecordCode, err)
			continue
		}
		im.recordCodes.add("", wi.RecordCode, created.Identity())
		im.readableCodes.add("", wi.RecordCode, created.Code)
		im.stepRolesAdding[roleID] = append(im.stepRolesAdding[roleID], mwanachamaagency.RecordPermissionCode(created.Code, models.RowActionAdd, mwanachamaagency.RecordFieldStar))
		im.noteProposedFieldCodes(wi.Questions, created)
		im.Counted("records")
	}
}
