# ADR 0002 — Go cabinet service and Docker Compose

- Status: Accepted
- Date: 2026-12-05

## Context

The cabinet should run on a local Linux host and work with the internet disconnected. Its service coordinates sessions and hardware processes. The hardest production risks are physical device access, capture latency, and recovery when hardware or software fails. A .NET prototype demonstrated session startup, failure reporting, and reuse of the cabinet reservation.

## Decision

Build the cabinet service in Go, starting with the standard library. Keep the API, session state, and adapter in one service process for the first slice. Preserve the failed-start behavior in an HTTP regression test. A TypeScript browser client is the intended next layer when we build the UI. Keep capture and native controller timing at their respective media process and firmware boundaries.

Use Docker Compose to describe the local deployment. GitHub Actions runs the tests, starts the Compose service, runs the regression against the container, and packages that tested image for local use. Version the Compose file and document host setup. Automate physical host configuration when a repeatable need emerges.

## Alternatives

- ASP.NET Core can serve this API and had the benefit of existing familiarity. The team chose Go for the Linux service and device-process supervision work. The prototype established behavior we can carry forward. We have no comparative performance measurements.
- An all-TypeScript application would share tooling across the browser and server. Go gives the host service its own binary build and leaves browser interaction to TypeScript.
- Ansible could provision a replacement Linux host. Alchemy could manage Docker or provider-backed resources. Compose covers the first deployment, where the host already has Docker and the fake adapter needs no device access.

## Consequences

Contributors need Docker or the Go version in [go.mod](../../../go.mod). The first container runs one fake adapter and holds session state in memory. Real adapters will need verification of Linux device access and recovery after a crash or interrupted command before going into service. The [development guide](../../software/development.md) explains the current build and offline startup.
