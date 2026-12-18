# MeshShare

MeshShare distributes a single file over TCP from multiple seeders. A small HTTP tracker introduces peers. The downloader trusts a locally supplied manifest and verifies each 512 KiB chunk before writing it. The implementation uses the Go standard library.

## Architecture

```text
                 HTTP POST heartbeat
   Seeder A ────────────┐
   Seeder B ────────────┴─► Tracker ◄── GET discovery ── Downloader
      │   │                                                 │
      └───┴──── TCP sessions, 16 KiB blocks ◄───────────────►│
                                                            ▼
  Trusted .mesh ──► expected hashes ──► verified writes ──► .part
                                                            │
                                                sync + hard link
                                                            ▼
                                                       final file
```

The tracker keeps addresses in memory and never handles file data. Only complete sources serve files. The downloader ranks missing chunks by the number of connected peers offering them. With full seeders, ties follow file order.

## Run locally

Use Linux or WSL with Go 1.27.5, Make and a C compiler for race detection. Use a Linux filesystem supporting file locks and hard links. Run from the repository root.

```sh
make build
bin/meshshare help
mkdir -p demo
dd if=/dev/urandom of=demo/movie.bin bs=1M count=32
bin/meshshare create demo/movie.bin
bin/tracker -listen 127.0.0.1:8080 -expiry 45s
```

Leave the tracker running. Start each seeder in its own terminal.

```sh
bin/meshshare seed -listen 127.0.0.1:9001 -heartbeat 15s demo/movie.bin
bin/meshshare seed -listen 127.0.0.1:9002 -heartbeat 15s demo/movie.bin
```

In another terminal, download and compare.

```sh
bin/meshshare download -out downloads demo/movie.bin.mesh
sha256sum demo/movie.bin downloads/movie.bin
cmp demo/movie.bin downloads/movie.bin
```

| Invocation | Behavior and defaults |
|---|---|
| `meshshare create FILE` | Writes FILE.mesh exclusively. Existing manifests are preserved. |
| `meshshare seed [-tracker URL] [-listen ADDR] [-heartbeat DURATION] FILE` | Hashes the file and serves on :9000. Heartbeat every 15s. |
| `meshshare download [-tracker URL] [-out DIR] MANIFEST` | Defaults to downloads. Refuses existing destinations. |
| `meshshare help` | Lists commands. Use seed -h or download -h for flags. |
| `tracker [-listen ADDR] [-expiry DURATION]` | Defaults to :8080 and 45s. |

Flags precede positional arguments. The tracker URL defaults to http://127.0.0.1:8080. Across hosts, supply the same reachable tracker URL, allow incoming TCP to the advertised port and keep source basenames identical. Distribute the manifest separately over a trusted channel. Keep source files unchanged while serving.

## Docker Compose

With Docker Engine and Compose v2, run the demo in a fresh project.

```sh
docker compose -p meshdemo -f deploy/compose.yaml run --build --rm download
docker compose -p meshdemo -f deploy/compose.yaml down
```

A non-root fixture container creates a random 12 MiB file and manifest. Two seeders mount the source read-only. The downloader reads the manifest, prints both hashes and checks the result with cmp. The source and result volumes persist across down. Repeat the first command to resume an interruption or check an existing result. Choose a new project name for another fresh transfer. No host ports are published.

## Failure and recovery

Stop the downloader with Ctrl+C and repeat the same command. A new download creates a sized `.<hex FileID>.part` in the chosen directory. A restart hashes all existing ranges, including the short tail. Matching ranges are skipped. An unwritten hole matching an all-zero chunk is valid. A wrong-sized partial is preserved and rejected. A completed file becomes visible via a hard link after all chunks pass and the file is synced.

A failed request releases its claim. Other workers can pick it up or the next round refreshes discovery. Failed transfer endpoints are avoided when alternatives exist. Six rounds with waits of 1 through 5 seconds bound retries. Restart the command if the swarm was unavailable longer. An expired heartbeat removes a source from discovery. Existing sessions detect failure independently.

## Wire format

All integers are unsigned big-endian. Version 1 manifests are JSON with hexadecimal SHA-256 digests. FileID is SHA-256 over u32 basename byte length, UTF-8 basename, u64 file size, u32 chunk size and the ordered raw 32-byte chunk hashes. Empty files have zero chunks.

HTTP POST /announce?id=HEX&port=PORT registers or refreshes the remote IP and port. GET /announce?id=HEX discovers addresses. Both return a JSON array of host:port strings. The tracker accepts up to 4096 file groups and 256 endpoints per group.

The downloader sends a 68-byte handshake. The seeder replies in the same format, then sends its availability. Fields are byte 9, ASCII MESHSHARE, six zero bytes, raw FileID (32 bytes) and opaque PeerID (20 bytes). Each subsequent frame begins with u32 body length, excluding the prefix. Maximum body length is 16,393 bytes.

| Body | Payload after the one-byte type |
|---|---|
| Empty | Keepalive, no type byte |
| 1 availability | ceil(chunk count / 8) bytes, chunk i uses bit i mod 8 from the low end of byte i / 8 |
| 2 request | u32 chunk index, u32 offset within chunk, u32 length (1–16384) |
| 3 block | u32 index, u32 offset, 1–16384 data bytes |
| 4 cancel | Same fields as request. Best effort, synchronous servers have no pending response queue to retract. |

Requests stay within one chunk. Up to four requests are sent before reading ordered replies. A framing error, mismatched identity or unexpected response ends the session. Cancellation closes the connection.

## Verification

```sh
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test -cover ./...
make check
bash deploy/smoke.sh
go test ./internal/manifest -bench Generate -count=3
```

The smoke test uses loopback ports 18080, 19001 and 19002 and kills its own downloader before restarting it. CI runs make check (vet, race tests and both builds).

### Measured manifest generation

Go 1.27.5, Linux amd64, Intel Core i5-1240P, 8 MiB zero-filled temporary file repeatedly read from the same path. Three runs measured 6.001, 5.651 and 5.666 ms/op (1397.89, 1484.57 and 1480.54 MB/s), each with 13 allocations/op. These numbers include opening, reading and hashing a warm file. Network throughput and cold disk performance remain unmeasured.

## Scope and trade-offs

- Use a trusted private network, tracker, manifest and dedicated output directory. Traffic is unauthenticated and unencrypted. Peer IDs are random per process. Hashes alone cannot authenticate a publisher.
- No NAT traversal, reverse proxy support, tracker replication or automatic sharing of partial files. Tracker restart requires fresh announcements.
- Fixed 512 KiB chunks, 65,536 chunks maximum (32 GiB), 5 MiB JSON input limit. Recovery costs a full scan. Per-chunk fsync is omitted, so a power loss may require re-fetching data.
- Eight outbound sessions per round, 64 inbound per seeder. Waiting for all handshakes can delay fast peers. A bounded sample can miss sources in large swarms.

## Repository

`cmd/{meshshare,tracker}` contains entry points. `internal/{manifest,protocol,tracker,storage,peer,engine}` implements the transfer stack. `deploy/` contains the Dockerfile, Compose demo and process test. `.github/workflows/ci.yml` runs verification. See the [engineering guide](docs/ENGINEERING_GUIDE.md) for execution paths and interview questions.
