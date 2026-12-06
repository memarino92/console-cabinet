# Working on Console Cabinet

- Start with the [project vision](docs/vision.md) and [N64 milestone](docs/milestones/001-n64-vertical-slice.md). Original console hardware executes games.
- Read the [session API walkthrough](docs/software/session-api.md) before changing session state or adapter behavior. It points to the relevant Go files and explains who owns the cabinet reservation.
- When explaining a change, follow one request through the HTTP handler, session logic, and adapter. Define Go concepts as they come up and point to the test that demonstrates the behavior.
- Use the [development guide](docs/software/development.md) to run Go checks and verify Compose. Update the walkthrough and examples when public behavior, configuration, or development commands change.
- Record significant choices in [ADRs](docs/architecture/decisions/README.md). Distinguish simulated behavior, observed hardware behavior, and open questions.
