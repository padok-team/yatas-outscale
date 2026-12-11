package eim

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
)

// User is an EIM user reduced to what the checks need.
type User struct {
	Name         string
	ConsoleLogin bool
}

// AccessKey is an access key of an EIM user.
type AccessKey struct {
	ID         string
	User       string
	Created    time.Time // zero when unreadable
	RawCreated string
}

// UserPolicies are all the policy documents applying to a user: inline, linked
// and inherited from its groups.
type UserPolicies struct {
	User      string
	Documents []string
}

// paginate walks a FirstItem-paginated listing. key deduplicates the items, so
// an overlapping page never counts twice.
func paginate[T any](key func(T) string, page func(first int32) ([]T, bool, error)) ([]T, error) {
	var all []T
	seen := map[string]bool{}
	var first int32
	for {
		items, more, err := page(first)
		if err != nil {
			return nil, err
		}
		added := 0
		for _, item := range items {
			if k := key(item); !seen[k] {
				seen[k] = true
				all = append(all, item)
				added++
			}
		}
		if !more {
			return all, nil
		}
		if added == 0 {
			return nil, fmt.Errorf("pagination did not progress after %d items", len(all))
		}
		first = int32(len(all))
	}
}

func firstItem(first int32) *int32 {
	if first == 0 {
		return nil
	}
	return &first
}

// GetUsers lists the EIM users of the account.
func GetUsers(s internal.Session) ([]User, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	return paginate(func(u User) string { return u.Name }, func(first int32) ([]User, bool, error) {
		resp, _, err := s.Client.UserApi.ReadUsers(s.Auth).ReadUsersRequest(osc.ReadUsersRequest{FirstItem: firstItem(first)}).Execute()
		if err != nil {
			return nil, false, err
		}
		var users []User
		for _, u := range resp.GetUsers() {
			users = append(users, User{Name: u.GetUserName(), ConsoleLogin: u.GetOutscaleLoginAllowed()})
		}
		return users, resp.GetHasMoreItems(), nil
	})
}

// GetAccessKeys lists the access keys of every user.
func GetAccessKeys(s internal.Session, users []User) ([]AccessKey, error) {
	var keys []AccessKey
	for _, u := range users {
		resp, _, err := s.Client.AccessKeyApi.ReadAccessKeys(s.Auth).ReadAccessKeysRequest(osc.ReadAccessKeysRequest{UserName: osc.PtrString(u.Name)}).Execute()
		if err != nil {
			return nil, fmt.Errorf("access keys of %s: %w", u.Name, err)
		}
		for _, k := range resp.GetAccessKeys() {
			created := internal.ParseDate(k.GetCreationDate())
			keys = append(keys, AccessKey{ID: k.GetAccessKeyId(), User: u.Name, Created: created, RawCreated: k.GetCreationDate()})
		}
	}
	return keys, nil
}

// GetUserPolicies collects the policy documents of every user. Any error aborts:
// a partial list would report a user as harmless.
func GetUserPolicies(s internal.Session, users []User) ([]UserPolicies, error) {
	var out []UserPolicies
	managed := map[string]string{} // policy ORN -> default version document
	for _, u := range users {
		docs, err := policiesOfUser(s, u.Name, managed)
		if err != nil {
			return nil, fmt.Errorf("policies of %s: %w", u.Name, err)
		}
		out = append(out, UserPolicies{User: u.Name, Documents: docs})
	}
	return out, nil
}

func policiesOfUser(s internal.Session, user string, managed map[string]string) ([]string, error) {
	var docs []string

	// Inline policies of the user.
	names, _, err := s.Client.PolicyApi.ReadUserPolicies(s.Auth).ReadUserPoliciesRequest(osc.ReadUserPoliciesRequest{UserName: user}).Execute()
	if err != nil {
		return nil, err
	}
	for _, name := range names.GetPolicyNames() {
		resp, _, err := s.Client.PolicyApi.ReadUserPolicy(s.Auth).ReadUserPolicyRequest(osc.ReadUserPolicyRequest{UserName: user, PolicyName: name}).Execute()
		if err != nil {
			return nil, err
		}
		docs = append(docs, decode(resp.GetPolicyDocument()))
	}

	// Managed policies linked to the user.
	linked, err := paginate(linkedORN, func(first int32) ([]osc.LinkedPolicy, bool, error) {
		resp, _, err := s.Client.PolicyApi.ReadLinkedPolicies(s.Auth).ReadLinkedPoliciesRequest(osc.ReadLinkedPoliciesRequest{UserName: user, FirstItem: firstItem(first)}).Execute()
		if err != nil {
			return nil, false, err
		}
		return resp.GetPolicies(), resp.GetHasMoreItems(), nil
	})
	if err != nil {
		return nil, err
	}

	// Inline and managed policies of the user's groups.
	groups, _, err := s.Client.UserGroupApi.ReadUserGroupsPerUser(s.Auth).ReadUserGroupsPerUserRequest(osc.ReadUserGroupsPerUserRequest{UserName: user}).Execute()
	if err != nil {
		return nil, err
	}
	for _, g := range groups.GetUserGroups() {
		inline, err := paginate(func(p osc.InlinePolicy) string { return p.GetName() }, func(first int32) ([]osc.InlinePolicy, bool, error) {
			resp, _, err := s.Client.PolicyApi.ReadUserGroupPolicies(s.Auth).ReadUserGroupPoliciesRequest(osc.ReadUserGroupPoliciesRequest{
				UserGroupName: g.GetName(), UserGroupPath: g.Path, FirstItem: firstItem(first),
			}).Execute()
			if err != nil {
				return nil, false, err
			}
			return resp.GetPolicies(), resp.GetHasMoreItems(), nil
		})
		if err != nil {
			return nil, err
		}
		for _, p := range inline {
			docs = append(docs, decode(p.GetBody()))
		}

		groupLinked, err := paginate(linkedORN, func(first int32) ([]osc.LinkedPolicy, bool, error) {
			resp, _, err := s.Client.PolicyApi.ReadManagedPoliciesLinkedToUserGroup(s.Auth).ReadManagedPoliciesLinkedToUserGroupRequest(osc.ReadManagedPoliciesLinkedToUserGroupRequest{
				UserGroupName: g.GetName(), FirstItem: firstItem(first),
			}).Execute()
			if err != nil {
				return nil, false, err
			}
			return resp.GetPolicies(), resp.GetHasMoreItems(), nil
		})
		if err != nil {
			return nil, err
		}
		linked = append(linked, groupLinked...)
	}

	for _, p := range linked {
		orn := p.GetOrn()
		doc, ok := managed[orn]
		if !ok {
			if doc, err = managedDocument(s, orn); err != nil {
				return nil, err
			}
			managed[orn] = doc
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func linkedORN(p osc.LinkedPolicy) string { return p.GetOrn() }

func managedDocument(s internal.Session, orn string) (string, error) {
	policy, _, err := s.Client.PolicyApi.ReadPolicy(s.Auth).ReadPolicyRequest(osc.ReadPolicyRequest{PolicyOrn: orn}).Execute()
	if err != nil {
		return "", err
	}
	p := policy.GetPolicy()
	version, _, err := s.Client.PolicyApi.ReadPolicyVersion(s.Auth).ReadPolicyVersionRequest(osc.ReadPolicyVersionRequest{
		PolicyOrn: orn, VersionId: p.GetPolicyDefaultVersionId(),
	}).Execute()
	if err != nil {
		return "", err
	}
	v := version.GetPolicyVersion()
	return decode(v.GetBody()), nil
}

// decode URL-decodes a policy document when the API returns it encoded.
func decode(doc string) string {
	if strings.HasPrefix(strings.TrimSpace(doc), "%7B") {
		if d, err := url.QueryUnescape(doc); err == nil {
			return d
		}
	}
	return doc
}
