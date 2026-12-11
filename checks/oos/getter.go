package oos

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
)

// Setting is one property of a bucket. Err is set when it could not be read, so
// that it is never mistaken for "disabled" or "enabled".
type Setting struct {
	On  bool
	Err error
}

// Bucket is an OOS bucket and the properties the checks need.
type Bucket struct {
	Name       string
	Encryption Setting
	Versioning Setting
	ObjectLock Setting
	Lifecycle  Setting
	Public     Setting // On means the bucket is open to everyone
}

// newClient builds an S3 client for the OOS endpoint of the target's region.
func newClient(s internal.Session) (*s3.Client, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	keys, ok := s.Auth.Value(osc.ContextAWSv4).(osc.AWSv4)
	if !ok {
		return nil, internal.ErrNoSession
	}
	return s3.New(s3.Options{
		Region:       s.Target.Region,
		BaseEndpoint: aws.String("https://oos." + s.Target.Region + ".outscale.com"),
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(keys.AccessKey, keys.SecretKey, ""),
	}), nil
}

// setting turns an API answer into a Setting. absent is the error code meaning
// "this feature is not configured on the bucket".
func setting(on bool, err error, absent string) Setting {
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode() == absent {
		return Setting{}
	}
	if err != nil {
		return Setting{Err: err}
	}
	return Setting{On: on}
}

// GetBuckets lists the buckets and reads their configuration.
func GetBuckets(s internal.Session) ([]Bucket, error) {
	client, err := newClient(s)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	list, err := client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, err
	}
	var buckets []Bucket
	for _, b := range list.Buckets {
		name := b.Name
		bucket := Bucket{Name: aws.ToString(name)}

		enc, err := client.GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: name})
		bucket.Encryption = setting(err == nil && enc.ServerSideEncryptionConfiguration != nil && len(enc.ServerSideEncryptionConfiguration.Rules) > 0, err, "ServerSideEncryptionConfigurationNotFoundError")

		ver, err := client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: name})
		bucket.Versioning = setting(err == nil && string(ver.Status) == "Enabled", err, "")

		lock, err := client.GetObjectLockConfiguration(ctx, &s3.GetObjectLockConfigurationInput{Bucket: name})
		bucket.ObjectLock = setting(err == nil && lock.ObjectLockConfiguration != nil && string(lock.ObjectLockConfiguration.ObjectLockEnabled) == "Enabled", err, "ObjectLockConfigurationNotFoundError")

		life, err := client.GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{Bucket: name})
		bucket.Lifecycle = setting(err == nil && len(life.Rules) > 0, err, "NoSuchLifecycleConfiguration")

		bucket.Public = publicAccess(ctx, client, name)
		buckets = append(buckets, bucket)
	}
	return buckets, nil
}

// publicAccess reports whether the ACL or the policy opens the bucket.
func publicAccess(ctx context.Context, client *s3.Client, name *string) Setting {
	acl, err := client.GetBucketAcl(ctx, &s3.GetBucketAclInput{Bucket: name})
	if err != nil {
		return Setting{Err: err}
	}
	for _, g := range acl.Grants {
		if g.Grantee == nil {
			continue
		}
		switch aws.ToString(g.Grantee.URI) {
		case "http://acs.amazonaws.com/groups/global/AllUsers", "http://acs.amazonaws.com/groups/global/AuthenticatedUsers":
			return Setting{On: true}
		}
	}
	policy, err := client.GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: name})
	if err != nil {
		return setting(false, err, "NoSuchBucketPolicy")
	}
	public, err := policyIsPublic(aws.ToString(policy.Policy))
	return Setting{On: public, Err: err}
}

// policyIsPublic reports whether a statement allows any principal without a
// condition.
func policyIsPublic(document string) (bool, error) {
	var policy struct {
		Statement []struct {
			Effect    string
			Principal any
			Condition any
		}
	}
	if err := json.Unmarshal([]byte(document), &policy); err != nil {
		return false, err
	}
	for _, s := range policy.Statement {
		if s.Effect == "Allow" && s.Condition == nil && isEveryone(s.Principal) {
			return true, nil
		}
	}
	return false, nil
}

func isEveryone(principal any) bool {
	switch p := principal.(type) {
	case string:
		return p == "*"
	case []any:
		for _, v := range p {
			if isEveryone(v) {
				return true
			}
		}
	case map[string]any:
		for _, v := range p {
			if isEveryone(v) {
				return true
			}
		}
	}
	return false
}
