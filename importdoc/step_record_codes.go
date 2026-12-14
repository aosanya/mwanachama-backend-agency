package importdoc

import (
	"context"
)

func (im *Importer) applyReadableStepRecordCodes(ctx context.Context, in Request) {
	for _, wi := range in.WorkItems {
		readable := im.readableCodes.resolveOr(wi.RecordCode)
		if wi.RecordCode == "" || readable == wi.RecordCode {
			continue
		}
		id, ok := im.workItems.resolve(FirstNonEmpty(wi.ID, wi.Code))
		if !ok {
			continue
		}
		step, err := im.mgr.GetWorkItem(ctx, id)
		if err != nil {
			im.Fail("work item %q: %v", wi.Title, err)
			continue
		}
		if step.RecordCode == readable {
			continue
		}
		step.RecordCode = readable
		if _, err := im.mgr.UpdateWorkItem(ctx, step); err != nil {
			im.Fail("work item %q: %v", wi.Title, err)
		}
	}
}
