# Contributing

## Reporting a bug

Open an issue with the bug report form under **Issues, New issue**. A security problem is
not a bug report: follow [SECURITY.md](SECURITY.md) and report it privately.

## Proposing a change

Issues are welcome. For a change in behavior, open an issue first so it is agreed before
anyone writes it; for documentation and small fixes, a pull request on its own is fine.

## The flow

1. Branch from `main`.
2. Change the manifests, the skill or the install guide. Every manifest carries **one
   version**, and the test enforces it: bump all of them together or none.
3. Run `go test ./tools/manifests/...`. It must pass.
4. Open a pull request, as a draft while CI runs, with the template filled in.

## Licensing

Contributions are accepted under the Apache License 2.0 that covers this repository. There is
no separate agreement to sign.
