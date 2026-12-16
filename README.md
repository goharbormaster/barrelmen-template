# HarborMaster barrelman template

<a href="#contributors"><img src="https://img.shields.io/badge/all_contributors-0-orange.svg?style=flat-square" alt="All Contributors"></a>

A minimal [HarborMaster](https://github.com/goharbormaster/harbormaster)
**barrelman** (alerting) plugin you can copy to write your own: it
demonstrates the `Alerter` contract with a working generic delivery
(POST the alert JSON to a configured endpoint). Replace `Notify` in
`barrelman.go` with calls to your channel's API.

Barrelmen are standalone RPC binaries implementing `plugins.Alerter`
from the public SDK (`pkg/plugins` in the main repository) — the same
SDK drydocks use. HarborMaster ships with ready-made barrelmen (a
built-in log sink, Telegram, email, webhook), and anyone can write
one the same way. Full guide:
[docs/barrelmen.md](https://github.com/goharbormaster/harbormaster/blob/main/docs/barrelmen.md).

## Quickstart

1. **Rename the module** in `go.mod` (e.g.
   `github.com/<your-org>/harbormaster-<your-channel>`), and pick your
   barrelman name — the binary file stem becomes its name in
   HarborMaster (`<your-channel>.hbp`).
2. **Point the SDK replace** at a HarborMaster checkout next to this
   folder (`../harbormaster`), or at a tagged version once published.
3. **Implement the TODO** in `barrelman.go` (`Notify`): deliver the
   `Alert` (title, body, cluster, job, labels) through your channel.
   Declare connection fields in `schema.go` (give every field a
   `Hint`); validate them in `Init`.
4. **Test**: `go test ./...`
5. **Build** (the file stem is the barrelman name):

   ```bash
   CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -o mychannel.hbp .
   CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o mychannel.hbp .
   CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o mychannel.hbp .
   ```

6. **Install** into HarborMaster: upload the binary in the
   **Barrelmen** view, or from the CLI:
   `harbormaster barrelman install ./mychannel.hbp --name mychannel`.
   Then enable it and fill in its connection fields in a scope editor
   (Settings → Barrelmen has a **Send test alert** button; domain and
   cluster scopes have their own editors).

## Contract notes

- Scopes never inherit: global, domain, and cluster barrelmen each
  carry their own connections, templates, and rules. Your plugin only
  ever sees one scope's `Init` config.
- The host renders a message template (if configured) into
  `alert.Body` before `Notify`; titles stay as generated.
- `Notify` failures never fail the underlying job — the host retries
  once and logs delivery failures with rule/target context.
- Log structured JSON to stderr in hclog shape (`@message`/`@level`).

See [docs/barrelmen.md](https://github.com/goharbormaster/harbormaster/blob/main/docs/barrelmen.md)
and the reference barrelmen in the main repository
(`src/plugins/barrelmen/`: telegram, email, webhook) for worked
examples.

Licensed under Apache-2.0.


## Contributors

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->

This project follows the [all-contributors](https://github.com/all-contributors/all-contributors) specification. Contributions of any kind welcome!
