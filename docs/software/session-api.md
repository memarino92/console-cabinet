# How a cabinet session works

This slice runs one simulated N64 at a time. The fake adapter waits briefly to represent preparing a game and waiting for video. The API accepts one configured game ID, `demo-n64` by default. It needs no ROM files or connected devices.

## Follow a request through the Go code

1. [main.go](../../cmd/cabinet/main.go) starts the HTTP server, reads environment variables, and handles shutdown. A Go **context** lets the program signal that work should stop when the server shuts down.
2. [http.go](../../internal/cabinet/http.go) parses `POST /api/sessions`, checks the game ID, and calls the session service. The POST returns `201 Created` and a `Location` header pointing to the session.
3. [session.go](../../internal/cabinet/session.go) reserves the cabinet and records `PreparingGame` under a **mutex**, a lock that allows one request at a time to update shared state. The service starts a **goroutine**, a task Go can run concurrently, to prepare and start the N64. The task uses the server's context so it can continue after the POST returns.
4. [fake_n64.go](../../internal/cabinet/fake_n64.go) implements the adapter, the part of the service that would talk to hardware. The worker advances to `WaitingForVideo` and records `Running` on success. With `simulateStartupFailure` enabled, it records `Failed` and the video error.
5. `GET` reads a snapshot of the session. `DELETE` stops a running session and records `Completed`. Publishing `Failed` or `Completed` releases the reservation under the same lock, so a client that sees either state can immediately start a new session. Stopping an already failed or completed session is harmless, even while another session owns the cabinet.

Only the reservation and session data are updated under the mutex. The adapter runs outside that lock so the API remains responsive during startup and stop. Session IDs are opaque, and session history lives in memory until the process exits. The fake adapter leaves startup failures in a known idle state. A real adapter will need to verify that hardware is reusable before the service releases the reservation.

## HTTP endpoints

| Request | Result |
| --- | --- |
| `GET /healthz` | `204` once the API is accepting requests |
| `POST /api/sessions` | `201` with the new session and its URL. `400` for invalid input, `409` if the cabinet is reserved. |
| `GET /api/sessions/{id}` | `200` with `id`, `gameId`, `state`, and `failure` when present. `404` for an unknown ID. |
| `DELETE /api/sessions/{id}` | `204` for a stopped or terminal session. `404` for an unknown ID, `409` during startup or stop. |

### Try a failed start in PowerShell

Start the service first with `docker compose up --build`. Then run these requests in another terminal.

```powershell
$base = 'http://127.0.0.1:5211'
$first = Invoke-RestMethod "$base/api/sessions" -Method Post -ContentType 'application/json' -Body '{"gameId":"demo-n64","simulateStartupFailure":true}'
Invoke-RestMethod "$base/api/sessions/$($first.id)"
```

Repeat the GET until you see `Failed` and the fake adapter's video error. Start another session and repeat its GET until it reaches `Running`.

```powershell
$second = Invoke-RestMethod "$base/api/sessions" -Method Post -ContentType 'application/json' -Body '{"gameId":"demo-n64"}'
Invoke-RestMethod "$base/api/sessions/$($second.id)"
```

Then stop it with `Invoke-RestMethod "$base/api/sessions/$($second.id)" -Method Delete`.

[The HTTP regression test](../../internal/cabinet/http_test.go) runs this sequence automatically. It also checks that stopping the old failed session leaves the replacement's reservation in place.
