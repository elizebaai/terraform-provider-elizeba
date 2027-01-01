terraform {
  required_providers {
    elizeba = {
      source = "elizebaai/elizeba"
    }
  }
}

resource "elizeba_secret" "example" {
  name = "example"
  kind = "api_key"
  rotation_policy = {
    schedule = "0 3 1 * *"
    timezone = "UTC"
    status   = "active"
  }
}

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
