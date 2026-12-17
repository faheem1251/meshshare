# MeshShare milestones
Baseline passed with GOCACHE=/tmp/meshcache.
- [x] 1. Manifest validation, persistence and create
- [x] 2. Handshake and frames
- [x] 3. HTTP tracker and lifecycle
- [x] 4. Verified partial storage
- [x] 5. TCP sessions
- [x] 6. Parallel scheduling and retries
- [x] 7. CLI and Compose
- [x] 8. Integration, race and checksum verification
- [x] 9. README and engineering guide

## Verification on Linux amd64, Go 1.27.5

- Formatting, vet, normal tests, race tests, coverage and make check passed. Loopback tests needed execution outside the restricted sandbox.
- Statement coverage was 90.3% protocol, 82.0% engine, 81.9% manifest, 78.8% storage, 78.4% peer, 75.0% tracker and 50.0% meshshare CLI. The tracker executable was exercised by process and container tests, with no direct Go test coverage.
- Compose transferred 12 MiB with two configured seeders. SHA-256 and cmp matched.
- The 64 MiB process test recovered 1/128 chunks after SIGKILL. SHA-256 and cmp matched after completion.
- See README for benchmark conditions and limits. Public-network security, power-loss testing and optional swarm features remain outside this verification.
