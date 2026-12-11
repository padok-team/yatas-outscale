package oos

import (
	"errors"
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_bucketChecks(t *testing.T) {
	in := func(s Setting) internal.Fetched[Bucket] {
		return internal.Fetched[Bucket]{Items: []Bucket{{Name: "b", Encryption: s, Versioning: s, ObjectLock: s, Lifecycle: s, Public: s}}}
	}
	checks := map[string]func(internal.Fetched[Bucket]) func(commons.CheckConfig, string){
		"encryption": checkIfEncrypted,
		"versioning": checkIfVersioned,
		"lock":       checkIfObjectLock,
		"lifecycle":  checkIfLifecycle,
		"public":     checkIfNotPublic,
	}
	for name, fn := range checks {
		on, off := "OK", "FAIL"
		if name == "public" {
			on, off = "FAIL", "OK"
		}
		for _, c := range []struct {
			s    Setting
			want string
		}{{Setting{On: true}, on}, {Setting{}, off}, {Setting{Err: errors.New("denied")}, "FAIL"}} {
			check := internal.RunCheck(func(cfg commons.CheckConfig) { fn(in(c.s))(cfg, "id") })
			if check.Status != c.want {
				t.Errorf("%s %+v: status = %s, want %s", name, c.s, check.Status, c.want)
			}
		}
	}
}

func Test_policyIsPublic(t *testing.T) {
	for doc, want := range map[string]bool{
		`{"Statement":[{"Effect":"Allow","Principal":"*"}]}`:                       true,
		`{"Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]}}]}`:             true,
		`{"Statement":[{"Effect":"Allow","Principal":{"AWS":"123"}}]}`:             false,
		`{"Statement":[{"Effect":"Deny","Principal":"*"}]}`:                        false,
		`{"Statement":[{"Effect":"Allow","Principal":"*","Condition":{"a":"b"}}]}`: false,
	} {
		if got, err := policyIsPublic(doc); err != nil || got != want {
			t.Errorf("%s: got %v, %v", doc, got, err)
		}
	}
}
