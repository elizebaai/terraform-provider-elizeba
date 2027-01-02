---
page_title: Elizeba Provider
description: Manage secret metadata and ordered target configuration.
---

# Elizeba provider

Use the provider source `elizebaai/elizeba`. The provider has no credential
arguments. Keep credentials out of HCL, plans, state, logs and metadata.

## Authentication

Set `ELIZEBA_ENDPOINT` to the trusted HTTPS platform API base URL.
Choose one method through process environment variables. Unset unused
variables completely. Empty values and mixed methods fail configuration.
The provider uses the same rules locally and in CI. It never switches
identity after a failed exchange.

For WorkOS Connect, set `ELIZEBA_ISSUER` to the trusted AuthKit HTTPS origin
without a trailing slash. Use distinct applications for the two grants.

- **Browser login.** Set `ELIZEBA_CLIENT_ID` to the public application ID.
  Unset `ELIZEBA_CLIENT_SECRET` and `ELIZEBA_TOKEN`. Run `elizeba auth login`
  with a CLI supporting WorkOS Connect. The CLI uses PKCE and stores the
  refresh token in the OS keychain. Use the same OS account, endpoint,
  issuer and client ID for Terraform. The platform administrator needs
  `secrets:catalog:manage:platform`. Run `elizeba auth logout` to remove
  the local session.
- **Machine access.** Set `ELIZEBA_CLIENT_ID` to the catalog application's
  machine client ID and inject `ELIZEBA_CLIENT_SECRET` from a secret store.
  Unset `ELIZEBA_TOKEN`. This works on a workstation or a runner without
  browser interaction or keychain access.
- **Existing bearer token.** Supply `ELIZEBA_TOKEN` and unset
  `ELIZEBA_ISSUER`, `ELIZEBA_CLIENT_ID` and `ELIZEBA_CLIENT_SECRET`.

Manage [secrets](resources/secret.md) and [targets](resources/secret_target.md).
Operational input and rotation are separate procedures. On HTTP 412, refresh
state and review a new plan before retrying.
