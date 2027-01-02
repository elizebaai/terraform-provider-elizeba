---
page_title: elizeba_secret Resource
description: Manage a catalog entry and its embedded rotation policy.
---

# elizeba_secret

```hcl
resource "elizeba_secret" "example" {
  name = "example"
  kind = "api_key"
  rotation_policy = {
    schedule = "0 3 1 * *"
    timezone = "UTC"
    status   = "active"
  }
}
```

Required strings are `name` and `kind`. Changing kind requires replacement.
Active names cannot change. Clear optional `description` with an empty string.
Optional `rotation_policy` requires string fields `timezone` and `status` and
accepts a `schedule` string. Removing it clears the policy.
Deletion revokes the entry. The computed `id` is the UUID.

Import with `terraform import elizeba_secret.example SECRET_UUID`.
