<p align="center">
<img src="docs/auditory.png" alt="yatas-logo" width="30%">
<p align="center">

# YATAS — Outscale plugin

Yet Another Testing &amp; Auditing Solution

`yatas-outscale` is a [YATAS](https://github.com/padok-team/yatas) plugin that audits **3DS Outscale accounts**, the same way [yatas-aws](https://github.com/padok-team/yatas-aws) audits AWS accounts and [yatas-azure](https://github.com/padok-team/yatas-azure) audits Azure subscriptions.

> **Status: draft.** The plugin loads, authenticates and runs one check (`OUTSCALE_BSU_001`). Not yet run against a real account.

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

| ID | Check | HDS | Mirrors (yatas-aws) |
| --- | --- | --- | --- |
| `OUTSCALE_BSU_001` | Every BSU volume has a completed snapshot < 24h | yes | EC2's snapshots are younger than a day old |

## Coverage

Outscale is IaaS-first: it has no managed database, GuardDuty, Config or KMS equivalent, so several yatas-aws HDS checks cannot exist on this provider. Gaps are recorded here as they are confirmed, rather than silently skipped.

## Development

```bash
make test      # go test ./...
make install   # build and install as version "local"
```

Architecture, check naming (`OUTSCALE_<CATEGORY>_<NNN>`, never reused) and test conventions follow `yatas-azure`: `checks/<category>/{getter.go, <category>.go, <check>.go, *_test.go}`, results returned through `internal.Fetched` so a fetch error becomes a failed check.
