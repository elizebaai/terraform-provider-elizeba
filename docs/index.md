---
page_title: Elizeba Provider
description: Manage secret metadata and ordered target configuration.
---

# Elizeba provider

Use the provider source `elizebaai/elizeba`. Set `ELIZEBA_ENDPOINT` to the trusted
HTTPS API base URL and supply `ELIZEBA_TOKEN` through the process environment.
The identity needs platform rotation management permission. The provider has
no credential arguments. Keep values out of all metadata and references.

Manage [secrets](resources/secret.md) and [targets](resources/secret_target.md).
Operational input and rotation are separate procedures. On HTTP 412, refresh
state and review a new plan before retrying.
