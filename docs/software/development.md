# Develop and deploy the first slice

## Local development

Install the Go version in [go.mod](../../go.mod) to build and test locally. The project uses Go's standard library, so there are no third-party Go modules to install.

```sh
go run ./cmd/cabinet
```

`./cmd/cabinet` is the directory containing the executable's `main` package. `./...` tells Go to check every package below the repository root.

```sh
gofmt -w cmd internal
go vet ./...
go test ./...
```

CI also runs `go test -race ./...` on Linux. The race detector checks for unsynchronized access to shared memory. It requires a supported C toolchain.

## Run with Docker Compose

Use a host with a Linux Docker engine or Docker Desktop with Linux containers enabled.

```sh
docker compose up --build
```

The [Dockerfile](../../Dockerfile) compiles the Go program in a build stage and copies the binary into a small runtime image. [Compose](../../compose.yaml) starts that image and publishes its HTTP port. Visit `http://127.0.0.1:5211/healthz` for an empty `204` response, or follow the [session walkthrough](session-api.md) to simulate a failure. Use `docker compose down` to stop and remove the service.

| Variable | Default | Applies to |
| --- | --- | --- |
| `CABINET_ADDR` | `127.0.0.1:5211` | Go server address when run directly. The image sets `:5211` inside the container. |
| `CABINET_PORT` | `5211` | Host port published by Compose. |
| `CABINET_BIND` | `127.0.0.1` | Host interface published by Compose. Set it to the host's LAN address for a test from a second machine on a trusted LAN. The prototype API has no authentication. |
| `CABINET_GAME_ID` | `demo-n64` | The accepted game ID for the fake adapter. |
| `CABINET_IMAGE` | `console-cabinet:dev` | Image tag Compose builds or loads. |

## What GitHub Actions checks

[CI](../../.github/workflows/ci.yml) checks Go formatting, runs `go vet`, and runs the regression in process with the race detector. It then builds and starts Compose and runs the same regression over HTTP against the container.

To repeat the container test locally with a running Compose service and the default game ID, set `CABINET_TEST_URL` to the server address. In PowerShell, run these commands in a separate terminal.

```powershell
$env:CABINET_TEST_URL = 'http://127.0.0.1:5211'
go test -count=1 -run '^TestFailedStartReleasesCabinet$' ./internal/cabinet
Remove-Item Env:CABINET_TEST_URL
```

Use a disposable instance for that test because it starts and stops sessions.

## Start the CI image offline

Download and extract the workflow artifact while online. It contains the tested image archive and the matching Compose file. The GitHub-hosted build currently targets Linux x86-64. On a compatible host with Docker already installed, load the archive and run Compose from the extracted directory. Replace `COMMIT_SHA` with the full SHA in the archive filename.

```sh
docker load -i console-cabinet-COMMIT_SHA.tar.gz
CABINET_IMAGE=console-cabinet:COMMIT_SHA docker compose up -d --no-build --pull never
```

The checkout and image build can use the internet. Starting the preloaded image needs no registry connection. The fake adapter needs no host device mappings. Document the Linux device and permission requirements alongside the first physical adapter.
