package models

import (
	"slices"
	"strings"
	"testing"
)

var ruleBacklogReadActions = []string{
	"taskmanager.backlog.rules_list",
	"taskmanager.backlog.decisions_list",
	"taskmanager.backlog.questions_list",
}

var ruleWriteActions = []string{
	"taskmanager.rule.create",
	"taskmanager.rule.update",
	"taskmanager.rule.set_status",
	"taskmanager.rule.supersede",
	"taskmanager.rule.answer",
	"taskmanager.rule.link",
	"taskmanager.rule.unlink",
	"taskmanager.rule.file_add",
	"taskmanager.rule.file_remove",
	"taskmanager.rule.note_resolve",
	"taskmanager.backlog_tag.add",
}

func ruleReadActions(t *testing.T) []string {
	t.Helper()
	var reads []string
	for _, action := range declaredTaskmanagerRuleActions(t) {
		if !slices.Contains(ruleWriteActions, action) {
			reads = append(reads, action)
		}
	}
	return slices.Concat(reads, ruleBacklogReadActions)
}

func roleMayCall(permissions []string, action string) bool {
	for _, code := range permissions {
		p, ok := LookupPermission(code)
		if ok && slices.Contains(p.Actions, action) {
			return true
		}
	}
	return false
}

func TestPermissionCatalog_RuleReadCarriesEveryRuleAndBacklogListRead(t *testing.T) {
	requirePermissionCarries(t, "rule.read", ruleReadActions(t)...)
}

func TestPermissionCatalog_RuleEditCarriesEveryRuleWriteAndTheBacklogTagAdd(t *testing.T) {
	requirePermissionCarries(t, "rule.edit", ruleWriteActions...)
}

func TestPermissionCatalog_RuleReadAndRuleEditAreGrantableTaskmanagerPermissions(t *testing.T) {
	for _, code := range []string{"rule.read", "rule.edit"} {
		p, ok := LookupPermission(code)
		if !ok {
			t.Fatalf("catalogue lacks %s", code)
		}
		if p.Locked {
			t.Errorf("%s is locked, want it givable to a role", code)
		}
		if p.Module != "taskmanager" {
			t.Errorf("%s module = %q, want taskmanager", code, p.Module)
		}
	}
}

func TestPermissionCatalog_RuleReadCarriesNoWriteAndRuleEditNoRead(t *testing.T) {
	read, _ := LookupPermission("rule.read")
	edit, _ := LookupPermission("rule.edit")
	for _, a := range ruleWriteActions {
		if slices.Contains(read.Actions, a) {
			t.Errorf("rule.read carries the write %s", a)
		}
	}
	for _, a := range ruleReadActions(t) {
		if slices.Contains(edit.Actions, a) {
			t.Errorf("rule.edit carries the read %s", a)
		}
	}
}

func TestPermissionCatalog_ARoleHoldingTheRulePermissionsMayCallEveryNewAction(t *testing.T) {
	reads := ruleReadActions(t)
	held := []string{"rule.read", "rule.edit"}
	for _, a := range slices.Concat(reads, ruleWriteActions) {
		if !roleMayCall(held, a) {
			t.Errorf("a role holding %v is refused %s", held, a)
		}
	}
}

func TestPermissionCatalog_ARoleWithoutTheRulePermissionsIsRefusedEveryNewAction(t *testing.T) {
	reads := ruleReadActions(t)
	for name, held := range map[string][]string{
		"none":               {},
		"task permissions":   {"task.read", "task.edit", "task.assign"},
		"backlog and cases":  {"backlog.manage", "case.vote"},
		"read of rules only": {"rule.read"},
		"edit of rules only": {"rule.edit"},
	} {
		for _, a := range slices.Concat(reads, ruleWriteActions) {
			want := slices.Contains(reads, a) && slices.Contains(held, "rule.read") ||
				slices.Contains(ruleWriteActions, a) && slices.Contains(held, "rule.edit")
			if got := roleMayCall(held, a); got != want {
				t.Errorf("role with %s: may call %s = %v, want %v", name, a, got, want)
			}
		}
	}
}

func TestPermissionCatalog_NoOtherPermissionCarriesTheNewRuleActions(t *testing.T) {
	reads := ruleReadActions(t)
	for _, p := range PermissionCatalog() {
		if p.Code == "rule.read" || p.Code == "rule.edit" {
			continue
		}
		for _, a := range slices.Concat(reads, ruleWriteActions) {
			if slices.Contains(p.Actions, a) {
				t.Errorf("%s also carries %s", p.Code, a)
			}
		}
	}
}

func TestPermissionCatalog_RuleReadAddsTheNoteAddAndNoteListsAndRuleEditOnlyTheNoteResolve(t *testing.T) {
	read, _ := LookupPermission("rule.read")
	edit, _ := LookupPermission("rule.edit")
	for _, a := range []string{"taskmanager.rule.note_add", "taskmanager.rule.note_list", "taskmanager.rule.note_list_of"} {
		if !slices.Contains(read.Actions, a) {
			t.Errorf("rule.read lacks %s, has %v", a, read.Actions)
		}
		if slices.Contains(edit.Actions, a) {
			t.Errorf("rule.edit carries %s, want it in rule.read only", a)
		}
	}
	if !slices.Contains(edit.Actions, "taskmanager.rule.note_resolve") {
		t.Errorf("rule.edit lacks taskmanager.rule.note_resolve, has %v", edit.Actions)
	}
	if slices.Contains(read.Actions, "taskmanager.rule.note_resolve") {
		t.Errorf("rule.read carries taskmanager.rule.note_resolve, want it in rule.edit only")
	}
}

func TestPermissionCatalog_RuleReadNoLongerCarriesTheRemovedOverlapList(t *testing.T) {
	for _, p := range PermissionCatalog() {
		if slices.Contains(p.Actions, "taskmanager.rule.overlap_list") {
			t.Errorf("%s still carries taskmanager.rule.overlap_list", p.Code)
		}
	}
}

func TestPermissionCatalog_EveryDeclaredRuleActionIsReadOrEditAndNoCatalogRuleActionIsUndeclared(t *testing.T) {
	declared := declaredTaskmanagerRuleActions(t)
	read, _ := LookupPermission("rule.read")
	edit, _ := LookupPermission("rule.edit")
	for _, a := range declared {
		if !slices.Contains(read.Actions, a) && !slices.Contains(edit.Actions, a) {
			t.Errorf("%s is declared but neither rule.read nor rule.edit carries it", a)
		}
	}
	for _, p := range []Permission{read, edit} {
		for _, a := range p.Actions {
			if strings.HasPrefix(a, "taskmanager.rule.") && !slices.Contains(declared, a) {
				t.Errorf("%s carries %s but no operations file declares it", p.Code, a)
			}
		}
	}
}
