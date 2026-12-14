package importdoc

import (
	"context"
	"fmt"

	mwanachamaagency "github.com/aosanya/mwanachama-backend-agency"
	"github.com/aosanya/mwanachama-backend-agency/models"
)

type refMap map[string]string

func (m refMap) add(id, code, newID string) {
	if id != "" {
		m[id] = newID
	}
	if code != "" {
		m[code] = newID
	}
}

func (m refMap) resolveOr(ref string) string {
	if id, ok := m[ref]; ok {
		return id
	}
	return ref
}

func (m refMap) resolve(ref string) (string, bool) {
	id, ok := m[ref]
	return id, ok
}

type Importer struct {
	mgr mwanachamaagency.AgencyManager

	draftID string
	result  Result

	roles         refMap
	goals         refMap
	objectives    refMap
	workflows     refMap
	workflowCodes refMap
	recordCodes   refMap
	readableCodes refMap
	workItems     refMap
	controls      refMap
	risks         refMap
	kept          keptCodes

	stepRolesAdding map[string][]string
}

func New(mgr mwanachamaagency.AgencyManager, draftID string) *Importer {
	return &Importer{
		mgr:           mgr,
		draftID:       draftID,
		result:        Result{DraftID: draftID, Created: map[string]int{}},
		roles:         refMap{},
		goals:         refMap{},
		objectives:    refMap{},
		workflows:     refMap{},
		workflowCodes: refMap{},
		recordCodes:   refMap{},
		readableCodes: refMap{},
		workItems:     refMap{},
		controls:      refMap{},
		risks:         refMap{},

		stepRolesAdding: map[string][]string{},
	}
}

func (im *Importer) Fail(format string, args ...any) {
	im.result.Errors = append(im.result.Errors, fmt.Sprintf(format, args...))
}

func (im *Importer) Counted(section string) {
	im.result.Created[section]++
}

func (im *Importer) target(targetType, ref string) (string, error) {
	var m refMap
	switch models.TargetType(targetType) {
	case models.TargetTypeRole:
		m = im.roles
	case models.TargetTypeGoal:
		m = im.goals
	case models.TargetTypeObjective:
		m = im.objectives
	case models.TargetTypeWorkflow:
		m = im.workflows
	case models.TargetTypeWorkItem:
		m = im.workItems
	default:
		return "", fmt.Errorf("unknown target_type %q", targetType)
	}
	id, ok := m.resolve(ref)
	if !ok {
		return "", fmt.Errorf("unknown %s %q", targetType, ref)
	}
	return id, nil
}

func (im *Importer) Apply(ctx context.Context, in Request) {
	in = in.withAccountableRolesFolded()
	im.kept = keptCodesOf(in)
	ctx = im.kept.reserving(ctx)
	for _, r := range in.Roles {
		created, err := im.mgr.CreateRole(im.kept.keeping(ctx, r.Code), models.Role{DraftID: im.draftID, Name: r.Name, Description: r.Description, Permissions: WithoutRecordPermissions(r.Permissions)})
		if err != nil {
			im.Fail("role %q: %v", r.Name, err)
			continue
		}
		im.roles.add(r.ID, r.Code, created.ID)
		im.Counted("roles")
	}

	for _, g := range in.Goals {
		created, err := im.mgr.CreateGoal(im.kept.keeping(ctx, g.Code), models.Goal{DraftID: im.draftID,
			Title:       g.Title,
			Description: g.Description,
			Ordinality:  g.Ordinality,
		})
		if err != nil {
			im.Fail("goal %q: %v", g.Title, err)
			continue
		}
		im.goals.add(g.ID, g.Code, created.ID)
		im.Counted("goals")
	}

	for _, o := range in.Objectives {
		goalID, ok := im.goals.resolve(o.GoalID)
		if !ok {
			im.Fail("objective %q: unknown goal %q", o.Title, o.GoalID)
			continue
		}
		created, err := im.mgr.CreateObjective(im.kept.keeping(ctx, o.Code), models.Objective{DraftID: im.draftID,
			GoalID:      goalID,
			Title:       o.Title,
			Description: o.Description,
			Ordinality:  o.Ordinality,
		})
		if err != nil {
			im.Fail("objective %q: %v", o.Title, err)
			continue
		}
		im.objectives.add(o.ID, o.Code, created.ID)
		im.Counted("objectives")
	}

	for _, w := range in.Workflows {
		created, err := im.mgr.CreateWorkflow(im.kept.keeping(ctx, w.Code), models.Workflow{DraftID: im.draftID,
			Name:        w.Name,
			Description: w.Description,
			Ordinality:  w.Ordinality,
			EventFlows:  w.EventFlows,
		})
		if err != nil {
			im.Fail("workflow %q: %v", w.Name, err)
			continue
		}
		im.workflows.add(w.ID, w.Code, created.ID)
		im.workflowCodes[created.ID] = created.Code
		im.Counted("workflows")
	}

	im.applyWorkItems(ctx, in.workItemsWhere(false))
	im.applyRecords(ctx, in)
	im.applyStepRecords(ctx, in)
	im.applyRolePermissions(ctx, in)
	im.applyWorkItems(ctx, in.workItemsWhere(true))
	im.applyWorkflowSubjects(ctx, in)
	im.applyStepSubjectSettings(ctx, in)
	im.applyReadableStepRecordCodes(ctx, in)

	im.applyWorkflowObjectives(ctx, in)

	for _, c := range in.controls() {
		workflowID := ""
		if c.WorkflowID != "" {
			resolved, ok := im.workflows.resolve(c.WorkflowID)
			if !ok {
				im.Fail("control %q: unknown workflow %q", c.Code, c.WorkflowID)
				continue
			}
			workflowID = resolved
		}
		created, err := im.mgr.CreateControl(im.kept.keeping(ctx, c.Code), models.Control{
			DraftID: im.draftID, Text: c.Text, Action: c.Action,
			CondField: c.CondField, CondOperator: c.CondOperator, CondValue: c.CondValue,
			OnBreach: c.OnBreach, WorkflowID: workflowID, Severity: c.Severity,
		})
		if err != nil {
			im.Fail("control %q: %v", c.Code, err)
			continue
		}
		im.controls.add(c.ID, c.Code, created.ID)
		im.Counted("controls")
	}

	for _, r := range in.Risks {
		created, err := im.mgr.CreateRisk(im.kept.keeping(ctx, r.Code), models.Risk{DraftID: im.draftID, Title: r.Title, TopEvent: r.TopEvent, Hazard: r.Hazard, Owner: r.Owner})
		if err != nil {
			im.Fail("risk %q: %v", r.Code, err)
			continue
		}
		im.risks.add(r.ID, r.Code, created.ID)
		im.Counted("risks")
	}

	for _, p := range in.RiskPathways {
		riskID, ok := im.risks.resolve(p.RiskID)
		if !ok {
			im.Fail("risk pathway %q: unknown risk %q", p.Code, p.RiskID)
			continue
		}
		if _, err := im.mgr.CreateRiskPathway(ctx, models.RiskPathway{DraftID: im.draftID, RiskID: riskID, Side: p.Side, Title: p.Title, Scenario: p.Scenario}); err != nil {
			im.Fail("risk pathway %q: %v", p.Code, err)
			continue
		}
		im.Counted("risk_pathways")
	}

	for _, a := range in.controlAttachments() {
		ref := FirstNonEmpty(a.ControlCode, a.ControlID)
		controlID, ok := im.controls.resolve(ref)
		if !ok {
			im.Fail("control attachment: unknown control %q", ref)
			continue
		}
		targetID, err := im.target(a.TargetType, FirstNonEmpty(a.TargetCode, a.TargetID))
		if err != nil {
			im.Fail("control attachment %q: %v", ref, err)
			continue
		}
		if _, err := im.mgr.CreateControlAttachment(ctx, controlID, models.TargetType(a.TargetType), targetID); err != nil {
			im.Fail("control attachment %q: %v", ref, err)
			continue
		}
		im.Counted("control_attachments")
	}

	im.applyHome(ctx, in)

	im.applyModules(ctx, in)
}

func FirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func OpenDraft(ctx context.Context, mgr mwanachamaagency.AgencyManager, description string) (models.Draft, error) {
	open, err := mgr.ListDrafts(ctx, mwanachamaagency.DraftFilter{Status: string(models.DraftStatusOpen)})
	if err != nil {
		return models.Draft{}, err
	}
	if len(open) == 0 {
		return mgr.CreateDraft(ctx, description, "", "")
	}
	return mgr.UpdateDraftDescription(ctx, open[0].ID, description)
}

func (im *Importer) Result() Result { return im.result }

func (im *Importer) Manager() mwanachamaagency.AgencyManager { return im.mgr }

func (im *Importer) ResolveRole(ref string) (string, bool) { return im.roles.resolve(ref) }
