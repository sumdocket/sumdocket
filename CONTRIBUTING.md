# Contributing to Sumdocket

Issues and pull requests are welcome.

## What a change needs

Engine changes need exact arithmetic, a citation for every number, a refusal rather than
a guess, and a golden fixture for every rule. Tax behaviour that the rules in
[docs/rules.md](docs/rules.md) and the [decision records](docs/decisions/) do not
already settle is discussed in an issue before any code.

Follow the existing `.golangci.yml`, run `gofmt`, and keep `go test ./...` green.

## Before your first pull request is merged

Two things are checked automatically on every pull request:

1. **Sign-off.** Every commit is signed off under the
   [Developer Certificate of Origin](https://developercertificate.org/), certifying that
   you have the right to submit it. Use `git commit -s`.
2. **Contributor License Agreement.** On your first pull request a bot asks you to sign
   the [CLA](CLA.md). You sign once, with your GitHub account, and it covers all your
   future contributions.

### Why a CLA

You keep the copyright in your work. The CLA lets the maintainer also distribute the
project under terms other than the AGPL, for example in a hosted edition, while
guaranteeing (section 4) that everything merged here stays available under the AGPL in
this repository.

## Licence

Sumdocket is licensed under the [GNU Affero General Public License v3.0](LICENSE).
