package eim

import (
	"encoding/json"
	"regexp"
	"strings"
)

// elevatingActions are the calls that let a user grant itself more rights, in
// both syntaxes Outscale accepts: "api:" (OUTSCALE API) and "iam:" (EIM).
var elevatingActions = []string{
	"api:CreateAccessKey", "iam:CreateAccessKey",
	"api:CreatePolicyVersion", "iam:CreatePolicyVersion",
	"api:SetDefaultPolicyVersion", "iam:SetDefaultPolicyVersion",
	"api:LinkPolicy", "iam:AttachUserPolicy",
	"api:PutUserPolicy", "iam:PutUserPolicy",
	"api:AddUserToUserGroup", "iam:AddUserToGroup",
	"api:PutUserGroupPolicy", "iam:PutGroupPolicy",
	"api:LinkManagedPolicyToUserGroup", "iam:AttachGroupPolicy",
}

// stringList accepts both "x" and ["x", "y"].
type stringList []string

func (l *stringList) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*l = stringList{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*l = many
	return nil
}

type statement struct {
	Effect    string
	Action    stringList
	NotAction stringList
}

type statements []statement

// UnmarshalJSON accepts a single statement or a list of them.
func (s *statements) UnmarshalJSON(b []byte) error {
	if strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
		var one statement
		if err := json.Unmarshal(b, &one); err != nil {
			return err
		}
		*s = statements{one}
		return nil
	}
	var many []statement
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*s = many
	return nil
}

func matches(patterns []string, action string) bool {
	for _, p := range patterns {
		re := "(?i)^" + strings.ReplaceAll(regexp.QuoteMeta(p), `\*`, ".*") + "$"
		if ok, _ := regexp.MatchString(re, action); ok {
			return true
		}
	}
	return false
}

// applies reports whether the statement covers the action. NotAction is read
// conservatively, as covering everything it does not list.
func (s statement) applies(action string) bool {
	if len(s.NotAction) > 0 {
		return !matches(s.NotAction, action)
	}
	return matches(s.Action, action)
}

// elevations returns the elevating actions the documents allow and do not
// explicitly deny.
func elevations(documents []string) ([]string, error) {
	var all []statement
	for _, doc := range documents {
		var parsed struct{ Statement statements }
		if err := json.Unmarshal([]byte(doc), &parsed); err != nil {
			return nil, err
		}
		all = append(all, parsed.Statement...)
	}
	var found []string
	for _, action := range elevatingActions {
		allowed, denied := false, false
		for _, s := range all {
			if !s.applies(action) {
				continue
			}
			switch strings.ToLower(s.Effect) {
			case "allow":
				allowed = true
			case "deny":
				denied = true
			}
		}
		if allowed && !denied {
			found = append(found, action)
		}
	}
	return found, nil
}
