<p align="center">
<img src="docs/auditory.png" alt="yatas-logo" width="30%">
<p align="center">

# YATAS — Outscale plugin

Yet Another Testing &amp; Auditing Solution

`yatas-outscale` is a [YATAS](https://github.com/padok-team/yatas) plugin that audits **3DS Outscale accounts**, the same way [yatas-aws](https://github.com/padok-team/yatas-aws) audits AWS accounts and [yatas-azure](https://github.com/padok-team/yatas-azure) audits Azure subscriptions.

> **Status: draft.** 27 checks are implemented, unit-tested and have been run once against a real account (`OUTSCALE_LBU_001` found nothing to evaluate there).

Checks tagged `HDS` (Hébergeur de Données de Santé, the French health-data-hosting certification) run alone with `yatas --hds`.

## Getting started

1. Build and install the plugin locally:
   ```bash
   make install
   ```
2. Create a `.yatas.yml` (see [`.yatas.example.yml`](.yatas.example.yml)).
3. Export the API keys of the account(s) and run `yatas --hds`.

## Authentication

The plugin signs requests with an Outscale access key / secret key pair (AWS Signature v4, as the official SDK does). `.yatas.yml` only **names the environment variables** holding them (`access_key_env`, `secret_key_env`, default `OSC_ACCESS_KEY` / `OSC_SECRET_KEY`), so the file can be committed and one run can audit several accounts. Keys written inline (`access_key`, `secret_key`) are rejected.

Missing keys, or an API error, show up as a `FAIL` ("Unable to evaluate …"), never as a false "compliant".

The account's regions include `eu-west-2` (Paris), `cloudgouv-eu-west-1` (SecNumCloud), `us-east-2`, `us-west-1`, `ap-northeast-1`.

## Checks

| ID | Check | HDS | YAMAS control | Mirrors (yatas-aws) |
| --- | --- | --- | --- | --- |
| `OUTSCALE_BSU_001` | Every BSU volume has a completed snapshot < 24h | yes | DATA_020 (partial) | EC2's snapshots are younger than a day old |
| `OUTSCALE_NET_001` | The account has a single Net | no (rough proxy, not HDS) | SEC_009 (proxy) | VPC can't be in the same account |
| `OUTSCALE_NET_002` | Every Net has a public and a private subnet (public = route to an Internet Service) | yes | NET_002 | VPCs have private and public subnets |
| `OUTSCALE_NET_003` | Every Net has at least 2 subnets | yes | NET_001 | VPC have at least 2 subnets |
| `OUTSCALE_NET_004` | Subnets of a Net span at least 2 Subregions | yes | NET_001 | VPC's Subnets are in different zones |
| `OUTSCALE_SG_001` | No Security Group accepts 0.0.0.0/0 except on 80/443 (ICMP ignored) | yes | NET_005, NET_004 | RDS have properly restricted security groups |
| `OUTSCALE_LBU_001` | Internet-facing load balancers only have HTTPS / SSL listeners | yes | DATA_017 | Cloudfronts only allow HTTPS or redirect to HTTPS |
| `OUTSCALE_AUDIT_001` | API logs (ApiLog) have entries from the last 7 days | yes | DATA_009 (substitute) | AWS Config is enabled in the account |
| `OUTSCALE_REGION_001` | The audited region is `eu-west-2` or `cloudgouv-eu-west-1` | yes | DATA_001 | n/a |
| `OUTSCALE_BSU_002` | Every BSU volume has a completed snapshot | no | | EC2 have snapshots |
| `OUTSCALE_BSU_003` | No BSU volume is unattached | no | | EC2's volumes are unused |
| `OUTSCALE_BSU_004` | No volume uses the magnetic `standard` type | no | | EC2 are using GP3 |
| `OUTSCALE_NET_005` | Net IP ranges are /20 or bigger | no | | VPC CIDRs are bigger than /20 |
| `OUTSCALE_VM_001` | No VM has a public IP | no | | EC2s don't have a public IP |
| `OUTSCALE_LBU_002` | Load balancers publish access logs | no | | ELB have access logs enabled |
| `OUTSCALE_CERT_001` | Server certificates have not expired | no | | ACM certificates are valid |
| `OUTSCALE_CERT_002` | Server certificates expire in more than 90 days | no | | ACM certificate expires in more than 90 days |
| `OUTSCALE_CERT_003` | Server certificates are used by a listener | no | | ACM certificates are used |
| `OUTSCALE_EIM_001` | EIM user access keys are younger than 90 days | yes | | IAM access key younger than 90 days |
| `OUTSCALE_EIM_002` | EIM users can't elevate their rights (inline, linked and group policies) | yes | | IAM User can't elevate rights |
| `OUTSCALE_EIM_003` | EIM users are not allowed to log in to the console | yes | | IAM Non-human users don't have console password |
| `OUTSCALE_OOS_001` | Buckets have default encryption | yes | | S3 are encrypted |
| `OUTSCALE_OOS_002` | Buckets are versioned | no | | S3 buckets are versioned |
| `OUTSCALE_OOS_003` | Buckets have object lock | no | | S3 buckets have the object lock option enabled |
| `OUTSCALE_OOS_004` | Buckets have lifecycle rules | no | | S3 buckets have a deletion policy |
| `OUTSCALE_OOS_005` | No bucket ACL or policy opens it to everyone | no | | S3 bucket have public access block enabled |
| `OUTSCALE_OKS_001` | OKS API access is whitelisted, not open to the world | yes | | EKS clusters have private endpoint or strict public access |

## Coverage

Outscale is IaaS-first: it has no managed database, GuardDuty, Config or KMS equivalent, so several yatas-aws HDS checks cannot exist on this provider. Gaps are recorded here as they are confirmed, rather than silently skipped.

Known gaps against the YAMAS V3.0.0 landing-zone controls (no OAPI equivalent, not faked):

- **A&C_012 (MFA) and A&C_013 (password policy):** the EIM `User` model has no MFA attribute and OAPI has no password-policy endpoint.
- **NET_007 (egress logged):** no flow-logs API found in `osc-sdk-go` v2.36.0 (`ApiLog` only covers API calls).
- **AUD_001 (security analysis tool):** no GuardDuty-like service.
- **`OUTSCALE_AUDIT_001`** only proves API logs exist and are readable; it cannot prove they are reviewed (DATA_009 also requires regular review).
- **`OUTSCALE_LBU_001`** cannot see HTTP to HTTPS redirects, so a clear-text listener is reported even if the app redirects.
- Process / documentation controls (A&C_006/007/009/015, SEC_005, SEC_011) and every Applications control are audited by interview, not by the API.

## AWS checks without an Outscale equivalent

| yatas-aws checks | Why |
| --- | --- |
| RDS / Aurora, DynamoDB, Lambda, SQS, API Gateway, ECR, Cognito | No such managed service (database network exposure is covered by `OUTSCALE_SG_001`) |
| GuardDuty, CloudFront | No threat detection nor CDN service |
| CloudTrail, Config | Only API logs, covered by `OUTSCALE_AUDIT_001` |
| EBS and snapshot encryption | The API exposes no encryption attribute on volumes or snapshots |
| VPC flow logs | No flow logs API found |
| VPC only one gateway | A Net can only have one Internet Service, so the check could never fail |
| Autoscaling (two zones, capacity below 80%) | A VM group lives in one Subnet and has no maximum capacity |
| EC2 monitoring option | No such attribute on VMs |
| IAM MFA, password policy, password unused for 120 days | Not exposed on EIM users |
| IAM roles can't elevate rights | EIM has no roles |
| ACM key algorithm, TLS 1.2 minimum | Not exposed by the API |
| S3 replication | Not supported by OOS |
| EKS logging | No logging field found on OKS clusters |
| SSM bastion audit logs | No SSM equivalent |

`OUTSCALE_OKS_001` needs the keys of the **root user**: the OKS API refuses EIM keys, and takes the secret key in a request header instead of a signature. With other keys the check reports that it could not be evaluated. To skip it, add it to `exclude` in `.yatas.yml`.

## Development

```bash
make test      # go test ./...
make install   # build and install as version "local"
```

Architecture, check naming (`OUTSCALE_<CATEGORY>_<NNN>`, never reused) and test conventions follow `yatas-azure`: `checks/<category>/{getter.go, <category>.go, <check>.go, *_test.go}`, results returned through `internal.Fetched` so a fetch error becomes a failed check.
