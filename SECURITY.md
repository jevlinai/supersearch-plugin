# Security policy

## Reporting a vulnerability

Report a vulnerability privately, through GitHub's private vulnerability reporting on this
repository: the **Security** tab, then **Report a vulnerability**. Never open a public issue
or pull request for one; a public report tells everyone before a fix exists.

Include what you can of:

- the file or manifest involved;
- the client and its version (Claude Code, Codex, Cursor, Gemini CLI);
- the steps that reproduce it;
- the impact: what an attacker gains, and from what position.

## What you can expect

An acknowledgment within five working days. A fix, and a GitHub security advisory published
before any public disclosure. Credit in the advisory if you want it; say so in the report.

## Scope

In scope: the plugin, marketplace, extension and registry files in this repository, and the
tests that check them. The plugin carries no key; a file that does is a vulnerability.

Out of scope, and where to go instead: the hosted server, the search router and the platform
are separate services with their own owners; report to them. The coding agents themselves
belong to their vendors.

## Supported versions

The latest release only. A fix ships as a new release, never as a patch to an old one.

## Bounty

There is no bounty program.
