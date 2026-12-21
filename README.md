# TESTAGRAM-ALGORITHM — bounded ranking logic and research

## Purpose in the Testagram ecosystem

The ranking research and deterministic evaluation component. It provides isolated experiments, candidate scoring research, reproducible ranking logic and offline quality evaluation to help improve relevance, diversity and feed quality.

**Boundary:** It is not an independently deployed ranking service. Review the repository's AGPL-3.0 obligations before copying or linking code into Main; integration is research/offline evaluation until licensing review approves more.


## Testagram's current nine-repository architecture (owner-approved)

This current contract supersedes older README references to six, seven or eight repositories and any conflicting historical deployment topology.

| Repository | Responsibility | Runtime boundary |
|---|---|---|
| blogger-and-GitHub- | Main webapp, sole production API, identity, authorization, D1 video catalogue, feeds, Blogger integration and releases | Sole product runtime |
| testagram-flutter-client- | Android/mobile UX, device media selection, native playback and client state | Client only; consumes Main APIs |
| testagram-api | Versioned API contracts, event schemas, OpenAPI, SDKs and compatibility rules | Contract authority; no runtime |
| actions-rank | Cross-repository CI, bounded ingestion orchestration, resource-policy checks and offline ranking evaluation | GitHub Actions control plane |
| federation | ActivityPub/WebFinger protocol primitives and serialization | Library; Main owns execution and identity |
| cdn- | Media-origin compatibility, HTTP range, cache and playback conformance tests | Compatibility tooling; no canonical media store |
| the-algorithm | Deterministic ranking logic, research and offline evaluation | No independent public ranking runtime |
| communitynotes | Community context/notes methodology, scoring research and offline evaluation | Main owns notes and moderation state |
| Testagram-backend- | Isolated temporary InstaBox video-discovery/validation worker and reusable ingestion logic | Optional bounded worker; not a second product backend |

### Unified video ingestion and delivery

The temporary InstaBox worker scans only public `blogspot.com` Atom feeds; custom-domain Blogger blogs remain supported through Main's normal synchronization path.

1. Main is authoritative for member identity, Google/Blogger grants, connected blog IDs, ownership, public visibility, the durable D1 video catalogue, feed APIs and deployment.
2. Actions Rank schedules or dispatches bounded jobs. The dedicated InstaBox worker in Testagram-backend- fetches Blogger post metadata and validates eligible video references; it does not own users, sessions, social records or the permanent catalogue.
3. Worker results use a versioned Testagram API contract. Main independently revalidates the member/blog/post relationship, visibility, canonical source and idempotency before upserting metadata.
4. Blogger remains the canonical binary host for public Blogger videos. D1 stores durable metadata and stable pagination keys, not video bytes. No temporary worker URL may enter a public feed.
5. The webapp and Flutter consume Main's public video/feed APIs. CDN and Flutter tests verify byte-range playback, seeking, buffering and Blogger's native video.g player.
6. Federation carries eligible public activity references without copying media. Ranking can reorder only Main-authorized candidate IDs. Community Notes adds separately attributed context and never silently edits source posts.
7. When InstaBox is idle or unavailable, previously indexed feed entries remain available. New discovery waits for the next successful run. Playback still depends on the canonical Blogger source being reachable.

### InstaBox resource and lifecycle policy

- Run only a dedicated video-ingestion workload, not the retired general-purpose Go API/PostgreSQL/MinIO stack.
- Wake only for real bounded jobs; no artificial keepalive probes or endless resume loops.
- Enforce job deadlines, concurrency limits, download byte caps, CPU/memory limits, disk watermarks, per-job scratch directories, log rotation and cleanup on success, failure, timeout and restart.
- Persist checkpoints and accepted metadata outside the worker before deleting scratch data. Never delete persistent databases, volumes or user media during cleanup.
- Allow provider auto-pause after each bounded batch. The orchestration runs hourly so even the default 30-minute idle policy can suspend the machine between jobs; it never wakes an operator-stopped machine. Disposable-machine deletion is allowed only after proving no durable state is stored on that machine.
- Keep secrets in approved GitHub Actions/Worker secret stores. Never put InstaBox credentials, Google grants or service tokens in client code, logs or committed files.
- Existing authentication, member-owned Blogger ownership and canonical production domains remain unchanged.

### Integration acceptance

Prove duplicate-safe discovery; Main-side ownership and visibility enforcement; durable feed availability while InstaBox is stopped; stable pagination; transient-fetch recovery; cleanup after success and crash; resource-limit enforcement; Blogger-native playback and HTTP range behavior; and no authentication regression. A green repository build alone is not system acceptance.

**This repository owns:** ranking research, deterministic scoring helpers, synthetic fixtures and offline evaluation. Main retrieves and authorizes candidates, applies product policy and performs final visibility checks. This repository must not become a separate public ranking service or database.

**Video integration:** provide bounded, explainable ranking signals for already-authorized video candidate IDs only. Ranking may never invent IDs, authorize access, alter ownership, bypass blocks/mutes/moderation or change pagination authorization. On timeout or invalid output, Main falls back safely.

---

# Testagram Recommendation and Feed Ranking

This repository ([Trendyzima/the-algorithm](https://github.com/Trendyzima/the-algorithm)) contains the private Testagram ranking service in `testagram-feed/`. The deployable service is built from `testagram-feed/Dockerfile`, listens on the private ranking network, and is called only by Testagram Backend.

## Product ownership

Testagram Backend is authoritative for identity, sessions, candidate retrieval, canonical posts, follows, blocks, mutes, visibility, moderation, pagination, and final authorization. This repository ranks a bounded set of Backend-authorized candidate IDs and returns ordering, scores, and bounded reason codes only. It cannot authorize, hydrate, create, or delete product records.

The broader repository also retains non-deployed research/reference source outside `testagram-feed/`. That material is not a Testagram runtime, is not built into the Testagram ranking container, and must not be imported as a runtime dependency or treated as a product service. The Testagram runtime source of truth is the standalone Go module under `testagram-feed/`.

## Runtime request flow

1. Flutter calls the public Testagram Backend API; it never calls this private ranker.
2. Backend authenticates the viewer and retrieves candidates under current product policy.
3. Backend sends at most 200 authorized candidates to `POST /v1/feed/rank` using a dedicated service bearer, API version, and request ID.
4. The ranker returns unique IDs from that submitted candidate set only.
5. Backend validates the response, rechecks current visibility and authorization, hydrates canonical records, and returns the feed to Flutter.
6. If ranking is unavailable, Backend uses its safe chronological fallback without widening access.

## Historical seven-repository baseline (superseded by the nine-repository architecture)

| Repository | Owns | Boundary with ranking |
|---|---|---|
| [Flutter Client](https://github.com/Trendyzima/testagram-flutter-client-) | Android/web UI and public API transport | Never receives or calls the ranker service credential |
| [Backend](https://github.com/Trendyzima/Testagram-backend-) | Canonical identity, sessions, PostgreSQL records, authorization, candidate retrieval and feed orchestration | Sole ranker caller; rechecks access after ranking |
| [Data Centre](https://github.com/Trendyzima/Testagram-data-centre-) | Private infrastructure, storage lifecycle, processing, backups and recovery | Supplies private runtime networking only |
| [CDN](https://github.com/Trendyzima/cdn-) | Authorized media byte delivery, caching, ranges and streaming | Not a ranking or authorization service |
| [Federated Content](https://github.com/Trendyzima/federated-content) | ActivityPub/WebFinger protocol state and remote delivery | Supplies eligible remote candidates only through Backend-owned authorization |
| **The Algorithm (this repository)** | Private candidate ranking | Returns ordering only; never grants access |
| [Testagram API](https://github.com/Trendyzima/testagram-api) | OpenAPI, private contracts, SDKs, immutable source pins and compatibility CI | Build/release governance only; never a runtime hop |

The canonical ownership map, host routing, service contracts, and locked release gates are maintained in the [Testagram API control plane](https://github.com/Trendyzima/testagram-api).

## Security invariants

- The ranker is reachable only on the private service network.
- The dedicated internal bearer is high entropy, independently rotated, and server-side only.
- User access and refresh tokens are not ranker credentials.
- Candidate provenance does not prove account linking, ownership, or visibility.
- The ranker cannot read product databases, session stores, or object storage.
- Backend rejects duplicate or foreign IDs and rechecks authorization before response.
- No service token, storage key, database credential, or private service URL is shipped in the client.

## Build and test

```sh
cd testagram-feed
go test -race ./...
INTERNAL_TOKEN='replace-with-a-long-random-secret' go run ./cmd/feed-api
```

See [the service contract](testagram-feed/API-CONTRACT.md) and [integration runbook](testagram-feed/INTEGRATION.md). The standalone container listens on port 8092 and must not publish that port to the public Internet.

## Shared integration references

- [Seven-repository ownership and request flow](https://github.com/Trendyzima/testagram-api/blob/main/docs/seven-repository-navigation.md)
- [Locked end-to-end acceptance gates](https://github.com/Trendyzima/testagram-api/blob/main/docs/integration/locked-seven-repository-acceptance.md)
- [Machine-readable service registry](https://github.com/Trendyzima/testagram-api/blob/main/contracts/registry/services.json)
- [Algorithm OpenAPI contract](https://github.com/Trendyzima/testagram-api/blob/main/contracts/upstream/algorithm/openapi.yaml)

## InstaBox sleep and recovery contract

The cross-organ contract is [InstaBox wake/recovery v1](https://github.com/Trendyzima/testagram-api/blob/main/contracts/operations/instabox-wake-recovery-v1.json). The public API/CDN edge owns provider wake; the private ranker must never call InstaBox lifecycle APIs or hold machine credentials.

- Keep the ranker stateless and private. `/healthz` reports process liveness; `/readyz` reports ranker readiness and must not be treated as proof that Backend is ready.
- Ranking remains optional. If the ranker is unavailable during machine/application recovery, Backend uses its safe chronological fallback and does not block authentication/publishing or widen candidate visibility.
- Requests remain bounded and authenticated with the dedicated service bearer, API version and stable request ID. Do not add a queue, durable product state or provider-wake loop to the ranker.
- Backend remains responsible for retry/deadline policy, candidate authorization before ranking and the final visibility/authorization check after ranking. A ranker response never grants access.
- Verify that a ranker outage during cold start degrades to the same safe chronological result and that recovery does not leak private candidate IDs or ranking credentials.
