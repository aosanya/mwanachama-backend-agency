package importdoc

import ()

func (in Request) EntityCount() int {
	return len(in.Roles) +
		len(in.Goals) +
		len(in.Objectives) +
		len(in.Workflows) +
		len(in.WorkflowObjectives) +
		len(in.WorkItems) +
		len(in.RoleAssignments) +
		len(in.Controls) +
		len(in.Values) +
		len(in.Rules) +
		len(in.ControlAttachments) +
		len(in.ValueAttachments) +
		len(in.RuleAttachments) +
		len(in.Records) +
		len(in.Risks) +
		len(in.RiskPathways)
}
