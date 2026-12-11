<p align="center">
<img src="docs/auditory.png" alt="yatas-logo" width="30%">
<p align="center">

# YATAS — Outscale plugin

Yet Another Testing &amp; Auditing Solution

`yatas-outscale` is a [YATAS](https://github.com/padok-team/yatas) plugin that audits **3DS Outscale accounts**, the same way [yatas-aws](https://github.com/padok-team/yatas-aws) audits AWS accounts and [yatas-azure](https://github.com/padok-team/yatas-azure) audits Azure subscriptions.

> **Status: draft.** Nine checks are implemented and unit-tested (see [Checks](#checks)). All HDS checks have been run against a real account, but `OUTSCALE_LBU_001` found no load balancer to evaluate there, so it is only validated by unit tests.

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

## Coverage

Outscale is IaaS-first: it has no managed database, GuardDuty, Config or KMS equivalent, so several yatas-aws HDS checks cannot exist on this provider. Gaps are recorded here as they are confirmed, rather than silently skipped.

Known gaps against the YAMAS V3.0.0 landing-zone controls (no OAPI equivalent, not faked):

- **A&C_012 (MFA) and A&C_013 (password policy):** the EIM `User` model has no MFA attribute and OAPI has no password-policy endpoint.
- **NET_007 (egress logged):** no flow-logs API found in `osc-sdk-go` v2.36.0 (`ApiLog` only covers API calls).
- **AUD_001 (security analysis tool):** no GuardDuty-like service.
- **`OUTSCALE_AUDIT_001`** only proves API logs exist and are readable; it cannot prove they are reviewed (DATA_009 also requires regular review).
- **`OUTSCALE_LBU_001`** cannot see HTTP to HTTPS redirects, so a clear-text listener is reported even if the app redirects.
- Process / documentation controls (A&C_006/007/009/015, SEC_005, SEC_011) and every Applications control are audited by interview, not by the API.

## Development

```bash
make test      # go test ./...
make install   # build and install as version "local"
```

Architecture, check naming (`OUTSCALE_<CATEGORY>_<NNN>`, never reused) and test conventions follow `yatas-azure`: `checks/<category>/{getter.go, <category>.go, <check>.go, *_test.go}`, results returned through `internal.Fetched` so a fetch error becomes a failed check.
