package models

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var operationActionPattern = regexp.MustCompile(`"action":\s*"([^"]+)"`)

const ownOperationsFile = "agency.operations.json"

const taskmanagerOperationsFile = "taskmanager.operations.json"

const taskmanagerOperationsOverrideEnv = "MWANACHAMA_TASKMANAGER_OPERATIONS"

func isAnotherReposOperationsFile(path string) bool {
	return filepath.Base(path) != ownOperationsFile
}

func declaredOperationActions(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("../../*/*.operations.json")
	if err != nil {
		t.Fatalf("glob the sibling operations files: %v", err)
	}
	if !slices.ContainsFunc(files, isAnotherReposOperationsFile) {
		t.Skip("skipped: no operations file of another repo found at ../../*/ besides this repo's own agency.operations.json (the mwanachama container's backend repos are not on disk beside this checkout), so the actions a permission names cannot be checked against the services that declare them")
	}
	if override := os.Getenv(taskmanagerOperationsOverrideEnv); override != "" {
		files = slices.DeleteFunc(files, func(f string) bool { return filepath.Base(f) == taskmanagerOperationsFile })
		files = append(files, override)
	}
	out := map[string]bool{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range operationActionPattern.FindAllSubmatch(raw, -1) {
			out[string(m[1])] = true
		}
	}
	return out
}

func requirePermissionCarries(t *testing.T, code string, actions ...string) {
	t.Helper()
	declared := declaredOperationActions(t)
	p, ok := LookupPermission(code)
	if !ok {
		t.Fatalf("catalogue lacks %s", code)
	}
	for _, a := range actions {
		if !declared[a] {
			t.Errorf("%s is named for %s but no operations file declares it", a, code)
		}
		if !slices.Contains(p.Actions, a) {
			t.Errorf("%s lacks action %s, has %v", code, a, p.Actions)
		}
	}
}

func declaredTaskmanagerRuleActions(t *testing.T) []string {
	t.Helper()
	var out []string
	for action := range declaredOperationActions(t) {
		if strings.HasPrefix(action, "taskmanager.rule.") {
			out = append(out, action)
		}
	}
	slices.Sort(out)
	return out
}
