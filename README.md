# TESTAGRAM-ALGORITHM — bounded ranking logic and research

## Purpose in the Testagram ecosystem

The ranking research and deterministic evaluation component. It provides isolated experiments, candidate scoring research, reproducible ranking logic and offline quality evaluation to help improve relevance, diversity and feed quality.

**Boundary:** It is not an independently deployed ranking service. Review the repository's AGPL-3.0 obligations before copying or linking code into Main; integration is research/offline evaluation until licensing review approves more.


## Testagram's current ten-node fusion mesh (nine core repositories plus one supporting Data Centre node)

This current contract supersedes older README references to six, seven or eight repositories and any conflicting historical deployment topology.

| Repository | Responsibility | Runtime boundary |
|---|---|---|
| blogger-and-GitHub- | Main webapp, sole production API, identity, authorization, D1 video catalogue, feeds, Blogger integration and releases | Sole product runtime |
| testagram-flutter-client- | Android/mobile UX, device media selection, native playback and client state | Client only; consumes Main APIs |
| testagram-api | Versioned API contracts, event schemas, OpenAPI, SDKs and compatibility rules | Contract authority; no runtime |
| actions-rank | Cross-repository CI, immutable metadata-only event ledger and receiver acknowledgments, resource-policy checks and offline evaluation; no production ingestion authority | GitHub Actions control plane only |
| federation | ActivityPub/WebFinger protocol primitives and serialization | Library; Main owns execution and identity |
| cdn- | Media-origin compatibility, HTTP range, cache and playback conformance tests | Compatibility tooling; no canonical media store |
| the-algorithm | Deterministic ranking logic, research and offline evaluation | No independent public ranking runtime |
| communitynotes | Community context/notes methodology, scoring research and offline evaluation | Main owns notes and moderation state |
| Testagram-backend- | Isolated temporary InstaBox video-discovery/validation worker and reusable ingestion logic | Optional bounded worker; not a second product backend |

### Unified video ingestion and delivery

The temporary InstaBox worker scans only public `blogspot.com` Atom feeds; custom-domain Blogger blogs remain supported through Main's normal synchronization path.

1. Main is authoritative for member identity, Google/Blogger grants, connected blog IDs, ownership, public visibility, the durable D1 video catalogue, feed APIs and deployment.
2. Main authorizes and schedules bounded jobs for the optional InstaBox worker in Testagram-backend-. The worker fetches public Blogger post metadata only and returns untrusted candidates for Main to revalidate; Actions Rank performs CI and offline evaluation, not production ingestion.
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

# Historical ranking artifacts — not a production service

The `testagram-feed/` module, Dockerfile, API contract and old runbooks are retained as historical research and offline-validation material. They do **not** describe an active Testagram production service, a private network hop, a deployable ranking API, or a VPS workload.

## Current Testagram boundary

- Main (`Trendyzima/blogger-and-GitHub-`) owns live candidate retrieval, identity, authorization, feed execution, final visibility checks and safe fallback.
- This repository contributes research, deterministic ranking experiments, synthetic fixtures and offline quality evaluation only.
- Actions Rank runs repository CI and offline evaluation on ephemeral GitHub-hosted runners. It does not call a private ranker service or hold production credentials.
- No production system calls `Testagram-backend-` or a standalone ranking container for ranking.
- Main may independently implement reviewed ranking behavior only after an explicit AGPL-3.0 compatibility review. Do not copy, link, bundle or deploy this repository's code into Main before that review.
- Ranking output never grants access, creates product records, changes ownership, overrides blocks/mutes/moderation, or widens visibility. Main must validate candidate IDs and reapply authorization.

## Offline research checks

The historical Go module can be built and tested locally for research and regression analysis. A successful container build is an offline artifact check, not evidence that a ranking service is deployed or part of the live request path.

```sh
cd testagram-feed
go test -race ./...
go vet ./...
```

Do not publish the container image, expose its port, configure private service credentials, or add a runtime dependency from Main or Flutter.

## Licensing boundary

This repository is AGPL-3.0. Review the license and obligations before any source reuse, linking, bundling, distribution or deployment. Until approved, consume only documented research findings and independently implemented compatible behavior.
