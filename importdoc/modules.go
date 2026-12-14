package importdoc

import (
	"context"

	mwanachamaagency "github.com/aosanya/mwanachama-backend-agency"
	"github.com/aosanya/mwanachama-backend-agency/models"
)

func (im *Importer) applyModules(ctx context.Context, in Request) {
	if len(in.Modules) == 0 {
		return
	}
	live, err := im.mgr.ListModules(ctx, im.draftID, mwanachamaagency.ModuleFilter{})
	if err != nil {
		im.Fail("modules: %v", err)
		return
	}
	byCode := make(map[string]models.Module, len(live))
	for _, m := range live {
		byCode[m.Code] = m
	}
	for _, m := range in.Modules {
		held, ok := byCode[m.Code]
		if !ok {
			continue
		}
		im.applyModuleMounts(ctx, held.ID, m)
		if !m.Enabled || held.Locked {
			continue
		}
		if _, err := im.mgr.SetModuleEnabled(ctx, im.draftID, held.ID, true); err != nil {
			im.Fail("module %q: %v", m.Code, err)
			continue
		}
		im.Counted("modules")
	}
}

func (im *Importer) applyModuleMounts(ctx context.Context, moduleID string, m Module) {
	mounts, err := models.ParseModuleMounts(string(m.Mounts))
	if err != nil || len(mounts) == 0 {
		return
	}
	if _, err := im.mgr.SetModuleMounts(ctx, moduleID, mounts); err != nil {
		im.Fail("module %q mounts: %v", m.Code, err)
	}
}
