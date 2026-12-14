package reviewruns

import (
	"context"

	mwanachamaagency "github.com/aosanya/mwanachama-backend-agency"
	agencymodels "github.com/aosanya/mwanachama-backend-agency/models"
	aimodels "github.com/aosanya/mwanachama-backend-ai/models"
)

type AIRoleLister interface {
	ListAIRoles(ctx context.Context, agencyID string) ([]aimodels.AIRole, error)
}

type AgencyRoleLister interface {
	ListRoles(ctx context.Context, draftID string, filter mwanachamaagency.RoleFilter) ([]agencymodels.Role, error)
	GetRole(ctx context.Context, id string) (agencymodels.Role, error)
}

func NewAIRoleAgentLister(roles AIRoleLister, agency AgencyRoleLister, agencyID string) RolesAgentsAgentLister {
	return func(ctx context.Context, draftID string) ([]RolesAgentsAgent, error) {
		held, err := roles.ListAIRoles(ctx, agencyID)
		if err != nil {
			return nil, err
		}
		if len(held) == 0 {
			return nil, nil
		}
		seats, err := agency.ListRoles(ctx, draftID, mwanachamaagency.RoleFilter{})
		if err != nil {
			return nil, err
		}
		codes := make(map[string]string, len(seats))
		seated := make(map[string]bool, len(seats))
		for _, s := range seats {
			codes[s.ID] = s.Code
			seated[s.Code] = s.Code != ""
		}
		agents := make([]RolesAgentsAgent, 0, len(held))
		for _, r := range held {
			agents = append(agents, RolesAgentsAgent{Name: r.Name, Description: r.Description, RoleCode: seatCodeOf(ctx, agency, codes, seated, r.AgencyRoleID)})
		}
		return agents, nil
	}
}

func seatCodeOf(ctx context.Context, agency AgencyRoleLister, codes map[string]string, seated map[string]bool, agencyRoleID string) string {
	if code, ok := codes[agencyRoleID]; ok || agencyRoleID == "" {
		return code
	}
	earlier, err := agency.GetRole(ctx, agencyRoleID)
	if err != nil || !seated[earlier.Code] {
		return ""
	}
	return earlier.Code
}
