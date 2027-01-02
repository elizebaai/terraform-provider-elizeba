# Elizeba Terraform provider

The provider uses [Go SDK v0.2.0](https://github.com/elizebaai/elizeba-go/tree/v0.2.0) and is licensed under Apache-2.0. WorkOS Connect is available alongside explicit bearer tokens.

See [authentication](docs/index.md#authentication) for browser login, machine credentials and explicit bearer tokens. Keep credentials outside Terraform configuration, plans and state.

Build with `go build .` and test with `go test ./...`. See [the example](examples/main.tf). The provider manages configuration only. It never submits values, requests provisioning or triggers rotations.

- `elizeba_secret` manages name, kind, description and the optional rotation policy. Import by secret UUID. Active secrets cannot be renamed. Use an empty description to clear its text. Deleting a secret revokes its catalog entry.
- `elizeba_secret_target` manages the parent ID, backend, reference, position and provisioning. Import as `secret_uuid/target_uuid`. Set dependencies to ensure creation in order. Verification settings are preserved and remain outside this preview. Removing a target disables it. The API can refuse deletion of the last active primary. Review destruction plans carefully.
- Writes are serialized within each provider instance. Each mutation reads a fresh ETag before submitting the change. On conflict, refresh and re-plan. Concurrent external writes before this read can change the plan assumptions.

Before publication, verify the registry namespace, review documentation and run acceptance tests against a dedicated fixture API. Publish versioned, signed release archives only after the signing identity is registered.

## Release checklist

1. Pin a reviewed SDK semantic version, run the tests and validate the
   [provider docs](docs/index.md) and example. Rehearse without signing
   with `goreleaser release --snapshot --clean --skip=sign,publish --parallelism 1`.
2. Confirm control of the elizebaai namespace and register the public
   signing key with the [Registry](https://developer.hashicorp.com/terraform/registry/providers/publishing).
   Require pull requests and passing tests on main. Protect version tags
   against updates and deletion and restrict who can create them. Before
   removing the reviewer, restrict the registry-signing environment to
   the main branch alone, remove all tag patterns, and audit workflows
   that can access it. Keep the release gate off during the transition.
   A GitHub-hosted runner builds unsigned archives. A fresh runner downloads
   the artifact by ID and verifies the six archives, manifest and checksums
   without checking out or running provider code.
3. Set SIGNING_FINGERPRINT to the registered uppercase 40-character fingerprint.
   Store the armored, passphrase-protected signing key in GPG_PRIVATE_KEY and
   its passphrase in GPG_PASSPHRASE in the protected environment. Only the
   signing step receives both. It removes its temporary keyring before the
   publisher runs. Configure TERRAFORM_PUBLISHER_CLIENT_ID and the
   TERRAFORM_PUBLISHER_PRIVATE_KEY environment secret for an App with
   Contents write on this repository alone.
   Enable the RELEASE_ENABLED repository variable only after review.
   Set RELEASE_ACTOR_ID as a repository variable to the numeric GitHub user
   ID of the authorized tag publisher. An unset or mismatched ID stops signing.
   Push a protected vX.Y.Z tag at the current main commit using that identity. A successful
   tag run of Go tests triggers the default branch workflow. It rebuilds
   from the same commit, checks the tag again and signs automatically.
   It creates a draft only. Verify all six downloaded ZIPs and the
   protocol 6 manifest with `sha256sum -c *_SHA256SUMS`. Verify the detached
   binary signature against the registered fingerprint before publishing.
4. Publish the reviewed GitHub release manually and connect the provider
   repository to the Registry. Check Registry ingestion and installation
   from a clean Terraform directory. Disable the release gate on failure.
