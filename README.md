# Elizeba Terraform provider

Development preview under Apache-2.0. This build pins a public commit of the [Go SDK](https://github.com/elizebaai/elizeba-go). The provider is not yet available through the Terraform Registry.

Set `ELIZEBA_ENDPOINT` to the HTTPS platform API base URL and supply `ELIZEBA_TOKEN` via the environment. The identity needs platform rotation management permission. Use only a trusted endpoint. Never put credential values in the catalog, Terraform configuration, plans or state.

Build with `go build .` and test with `go test ./...`. See [the example](examples/main.tf). The provider manages configuration only. It never submits values, requests provisioning or triggers rotations.

- `elizeba_secret` manages name, kind, description and the optional rotation policy. Import by secret UUID. Active secrets cannot be renamed. Use an empty description to clear its text. Deleting a secret revokes its catalog entry.
- `elizeba_secret_target` manages the parent ID, backend, reference, position and provisioning. Import as `secret_uuid/target_uuid`. Set dependencies to ensure creation in order. Verification settings are preserved and remain outside this preview. Removing a target disables it. The API can refuse deletion of the last active primary. Review destruction plans carefully.
- Writes are serialized within each provider instance. Each mutation reads a fresh ETag before submitting the change. On conflict, refresh and re-plan. Concurrent external writes before this read can change the plan assumptions.

Before publication, release the SDK, pin the released SDK version, verify the registry namespace, review documentation and run acceptance tests against a dedicated fixture API. Publish versioned, signed release archives only after the signing identity is registered.

## Release checklist

1. Pin a reviewed SDK semantic version, run the tests and validate the
   [provider docs](docs/index.md) and example. Rehearse without signing
   with `goreleaser release --snapshot --clean --skip=sign,publish --parallelism 1`.
2. Confirm control of the elizebaai namespace and register the public
   signing key with the [Registry](https://developer.hashicorp.com/terraform/registry/providers/publishing).
   Protect version tags and require approval for the registry-signing
   environment. Use an ephemeral isolated runner group restricted to the
   reviewed release workflow, with GPG backed by an external signing agent.
   Never attach a general signing runner to public pull requests.
3. Set SIGNING_FINGERPRINT to the uppercase 40-character signing fingerprint
   in that environment. Configure TERRAFORM_PUBLISHER_CLIENT_ID and the
   TERRAFORM_PUBLISHER_PRIVATE_KEY environment secret for an App with
   Contents write on this repository alone. Keep signing and publishing
   credentials separate. The runner needs GPG, GitHub CLI and GNU coreutils.
   Enable the RELEASE_ENABLED repository variable only after review.
   Dispatch the release workflow on a protected vX.Y.Z tag from main. It creates a draft. Verify all six downloaded ZIPs and the
   protocol 6 manifest with `sha256sum -c *_SHA256SUMS`. Verify the detached
   binary signature against the registered fingerprint before publishing.
4. Publish the reviewed GitHub release manually and connect the provider
   repository to the Registry. Check Registry ingestion and installation
   from a clean Terraform directory. Disable the release gate on failure.
