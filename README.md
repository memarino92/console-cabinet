# Console Cabinet

**Original console hardware. Networked game library. Software-defined control.**

Console Cabinet is an open-source experiment in running games on **real retro console motherboards** while remotely orchestrating game loading, controller input, power/reset, and low-latency video streaming over a local network.

The first goal is a complete **Nintendo 64 vertical slice**, not a finished rack or multi-console platform. The long-term ambition is a portable, offline-capable rack appliance suitable for meetups and conferences.

## How it works (proposed)

```text
Game library -> Go cabinet service -> hardware adapter -> real N64
Browser client -> controller bridge -> real N64
Real N64 -> HDMI capture -> LAN stream -> browser client
```

The console itself executes the game. Console Cabinet does **not** emulate its CPU/GPU.

## Project status

**Early software prototype.** The Go API can start, inspect, and stop sessions with a fake N64 adapter. A failed startup records the reason and frees the cabinet for another session. Hardware validation remains in the research stage.

## Run the session API

With Docker and Compose installed, run from the repository root.

```sh
docker compose up --build
```

The API listens at http://127.0.0.1:5211. To run without Docker, use the Go version in [go.mod](go.mod) and run `go run ./cmd/cabinet`.

- [Go walkthrough and API examples](docs/software/session-api.md)
- [CI, Compose, and offline image setup](docs/software/development.md)
- [Stack decision](docs/architecture/decisions/0002-go-cabinet-service.md)

## Start here
- [Vision and principles](docs/vision.md)
- [Architecture proposal](docs/architecture/overview.md)
- [N64 milestone and acceptance criteria](docs/milestones/001-n64-vertical-slice.md)
- [Candidate hardware bill of materials](docs/hardware/bill-of-materials.md)
- [Architecture decision records](docs/architecture/decisions/README.md)
- [Contributing](CONTRIBUTING.md)

## Roadmap
1. Validate real N64, ROM loader and HDMI capture.
2. Stream playable video/audio over wired Ethernet.
3. Bridge remote controller input into the native N64 port.
4. Orchestrate game selection and reset from the Go API.
5. Package a robust, offline-capable demo; then investigate additional consoles.

## Licensing

Repository-authored software and documentation are released under [MIT](LICENSE). Third-party dependencies and designs keep their own licenses. Hardware design licensing will be selected before original PCB design files are published. No copyrighted game images, BIOS files or console keys are distributed.
