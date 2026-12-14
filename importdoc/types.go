package importdoc

import (
	"encoding/json"
	"fmt"

	"github.com/aosanya/mwanachama-backend-agency/models"
)

type Agency struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Role struct {
	ID          string   `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type Goal struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Ordinality  int    `json:"ordinality"`
}

type Objective struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	GoalID      string `json:"goal_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Ordinality  int    `json:"ordinality"`
}

type Workflow struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Ordinality  int    `json:"ordinality"`
	EventFlows  string `json:"event_flows"`

	SubjectRecord string `json:"subject_record"`
}

type WorkItem struct {
	ID                string                  `json:"id"`
	Code              string                  `json:"code"`
	WorkflowID        string                  `json:"workflow_id"`
	ObjectiveID       string                  `json:"objective_id"`
	Title             string                  `json:"title"`
	Description       string                  `json:"description"`
	Ordinality        int                     `json:"ordinality"`
	Prompt            string                  `json:"prompt"`
	Kind              models.StepKind         `json:"kind"`
	RoleID            string                  `json:"role_id"`
	AccountableRoleID string                  `json:"accountable_role_id"`
	RunWorkflowID     string                  `json:"run_workflow_id"`
	FormName          string                  `json:"form_name"`
	Questions         []models.StepQuestion   `json:"questions"`
	Tool              string                  `json:"tool"`
	RecipientRoleID   string                  `json:"recipient_role_id"`
	SentStepID        string                  `json:"sent_step_id"`
	Routes            []models.StepRoute      `json:"routes"`
	OtherwiseStepID   string                  `json:"otherwise_step_id"`
	TimeLimitMinutes  int                     `json:"time_limit_minutes"`
	CancelWorkflowID  string                  `json:"cancel_workflow_id"`
	RowRecord         string                  `json:"row_record"`
	RecordCode        string                  `json:"record_code"`
	RowAction         string                  `json:"row_action"`
	SendBackDecision  string                  `json:"send_back_decision"`
	SendBackReason    string                  `json:"send_back_reason"`
	SetsSubject       []models.SubjectSetting `json:"sets_subject"`
}

func (wi WorkItem) writesARow() bool {
	return wi.RowRecord != "" || wi.RowAction != ""
}

func (in Request) workItemsWhere(writesARow bool) []WorkItem {
	var steps []WorkItem
	for _, wi := range in.WorkItems {
		if wi.writesARow() == writesARow {
			steps = append(steps, wi)
		}
	}
	return steps
}

type Record struct {
	ID               string                `json:"id"`
	Code             string                `json:"code"`
	WorkflowID       string                `json:"workflow_id"`
	Name             string                `json:"name"`
	FormName         string                `json:"form_name"`
	ItemName         string                `json:"item_name"`
	AddReplacedBy    string                `json:"add_replaced_by"`
	EditReplacedBy   string                `json:"edit_replaced_by"`
	DeleteReplacedBy string                `json:"delete_replaced_by"`
	Questions        []models.StepQuestion `json:"questions"`

	carriedRoleFields []string
}

type WorkflowObjective struct {
	WorkflowID  string `json:"workflow_id"`
	ObjectiveID string `json:"objective_id"`
}

type RoleAssignment struct {
	WorkItemID string `json:"work_item_id"`
	RoleID     string `json:"role_id"`
	Label      string `json:"label"`
}

type Statement struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Text string `json:"text"`
}

type Control struct {
	ID           string                 `json:"id"`
	Code         string                 `json:"code"`
	Text         string                 `json:"text"`
	Action       string                 `json:"action"`
	CondField    string                 `json:"cond_field"`
	CondOperator models.ControlOperator `json:"cond_operator"`
	CondValue    string                 `json:"cond_value"`
	OnBreach     models.ControlOnBreach `json:"on_breach"`
	WorkflowID   string                 `json:"workflow_id"`
	Severity     models.ControlSeverity `json:"severity"`
}

type Risk struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Title    string `json:"title"`
	TopEvent string `json:"top_event"`
	Hazard   string `json:"hazard"`
	Owner    string `json:"owner"`
}

type RiskPathway struct {
	ID       string          `json:"id"`
	Code     string          `json:"code"`
	RiskID   string          `json:"risk_id"`
	Side     models.RiskSide `json:"side"`
	Title    string          `json:"title"`
	Scenario string          `json:"scenario"`
}

type Attachment struct {
	ControlID   string `json:"control_id"`
	ControlCode string `json:"control_code"`
	ValueID     string `json:"value_id"`
	ValueCode   string `json:"value_code"`
	RuleID      string `json:"rule_id"`
	RuleCode    string `json:"rule_code"`
	TargetType  string `json:"target_type"`
	TargetID    string `json:"target_id"`
	TargetCode  string `json:"target_code"`
}

type Module struct {
	ID      string          `json:"id"`
	Code    string          `json:"code"`
	Enabled bool            `json:"enabled"`
	Mounts  json.RawMessage `json:"mounts,omitempty"`
}

func (in Request) checkMounts() error {
	for _, m := range in.Modules {
		mounts, err := models.ParseModuleMounts(string(m.Mounts))
		if err == nil {
			err = models.ValidateModuleMounts(m.Code, mounts)
		}
		if err != nil {
			return fmt.Errorf("module %q: %w", m.Code, err)
		}
	}
	return nil
}

type Template struct {
	Archetype string `json:"archetype"`
}

type Request struct {
	Name               string                     `json:"name"`
	Template           Template                   `json:"_template"`
	Agency             Agency                     `json:"agency"`
	Roles              []Role                     `json:"roles"`
	Goals              []Goal                     `json:"goals"`
	Objectives         []Objective                `json:"objectives"`
	Workflows          []Workflow                 `json:"workflows"`
	WorkflowObjectives []WorkflowObjective        `json:"workflow_objectives"`
	WorkItems          []WorkItem                 `json:"work_items"`
	RoleAssignments    []RoleAssignment           `json:"role_assignments"`
	Controls           []Control                  `json:"controls"`
	ControlAttachments []Attachment               `json:"control_attachments"`
	Values             []Statement                `json:"values"`
	Rules              []Statement                `json:"rules"`
	ValueAttachments   []Attachment               `json:"value_attachments"`
	RuleAttachments    []Attachment               `json:"rule_attachments"`
	Modules            []Module                   `json:"modules"`
	Records            []Record                   `json:"records"`
	Risks              []Risk                     `json:"risks"`
	RiskPathways       []RiskPathway              `json:"risk_pathways"`
	Home               []models.DocumentHomeNode  `json:"home"`
	Settings           map[string]json.RawMessage `json:"settings"`
	AgencySettings     map[string]json.RawMessage `json:"agency_settings"`
}

type Result struct {
	DraftID    string         `json:"draft_id"`
	Created    map[string]int `json:"created"`
	Errors     []string       `json:"errors,omitempty"`
	FieldCodes []FieldCode    `json:"field_codes,omitempty"`
}
