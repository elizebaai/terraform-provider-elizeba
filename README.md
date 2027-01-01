# Elizeba Terraform provider

Development preview under Apache-2.0. This build pins a public commit of the [Go SDK](https://github.com/elizebaai/elizeba-go). The provider is not yet available through the Terraform Registry.

Set `ELIZEBA_ENDPOINT` to the HTTPS platform API base URL and supply `ELIZEBA_TOKEN` via the environment. The identity needs platform rotation management permission. Use only a trusted endpoint. Never put credential values in the catalog, Terraform configuration, plans or state.

Build with `go build .` and test with `go test ./...`. See [the example](examples/main.tf). The provider manages configuration only. It never submits values, requests provisioning or triggers rotations.

- `elizeba_secret` manages name, kind, description and the optional rotation policy. Import by secret UUID. Active secrets cannot be renamed. Use an empty description to clear its text. Deleting a secret revokes its catalog entry.
- `elizeba_secret_target` manages the parent ID, backend, reference, position and provisioning. Import as `secret_uuid/target_uuid`. Set dependencies to ensure creation in order. Verification settings are preserved and remain outside this preview. Removing a target disables it. The API can refuse deletion of the last active primary. Review destruction plans carefully.
- Writes are serialized within each provider instance. Each mutation reads a fresh ETag before submitting the change. On conflict, refresh and re-plan. Concurrent external writes before this read can change the plan assumptions.

Before publication, release the SDK, pin the released SDK version, verify the registry namespace, review documentation and run acceptance tests against a dedicated fixture API. Publish versioned, signed release archives only after the signing identity is registered.
