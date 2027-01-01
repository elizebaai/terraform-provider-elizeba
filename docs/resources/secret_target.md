---
page_title: elizeba_secret_target Resource
description: Configure an ordered backend reference and provisioning policy.
---

# elizeba_secret_target

```hcl
resource "elizeba_secret_target" "primary" {
  secret_id = elizeba_secret.example.id
  backend   = "onepassword"
  reference = { path = "example/credential" }
  position  = 0
  provisioning = {
    kind           = "manual-input"
    channel        = "email"
    recipient      = "platform"
    template       = "renew-key"
    reminder_hours = 24
    max_reminders  = 3
    escalate_hours = 96
    escalate_to    = "on-call"
    timeout_hours  = 168
  }
}

resource "elizeba_secret_target" "secondary" {
  secret_id    = elizeba_secret.example.id
  backend      = "secret_manager"
  reference    = { path = "gsm/example" }
  position     = 1
  provisioning = { kind = "import-primary" }
  depends_on   = [elizeba_secret_target.primary]
}
```

Use the catalog entry from [elizeba_secret](secret.md). Required `secret_id`,
`backend` and string map `reference` require replacement when changed.
Use only `path` for onepassword, secret_manager and kubernetes, `repository`
and `name` for github, or a UUID `id` for encrypted_postgres.
Required integer `position` starts at zero. Create in order and refresh
siblings after reordering. The required `provisioning` object has a required
string `kind`, optional aliases `channel`, `recipient`, `template`, `escalate_to`
and optional integers `reminder_hours`, `max_reminders`, `escalate_hours`,
`timeout_hours`. Verification settings are preserved. Deletion disables
the target and may be refused for the final primary. The computed `id`
is the target UUID.

Import with `terraform import elizeba_secret_target.primary SECRET_UUID/TARGET_UUID`.
