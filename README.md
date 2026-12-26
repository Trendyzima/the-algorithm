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
| Testagram-data-centre- | Data-lifecycle, retention, expiry, deletion, recovery, privacy and resource-boundary conformance | Supporting conformance only; no runtime or data-plane authority |
| Testagram-backend- | Optional bounded Blogger video-feed metadata ingestion/staging worker | Metadata-only, four-hour scratch TTL; no general backend or media bytes |

### Video candidate ranking boundary

Main owns all feed discovery, identity, authorization, Blogger synchronization, D1 metadata and public feed execution. The optional bounded metadata worker belongs to Testagram-backend-, not this repository. This repository receives only candidate IDs and privacy-minimized ranking features after Main has authorized the candidate set.

1. Main verifies member identity, blog ownership, visibility, blocks, moderation and publication state before candidate selection.
2. This repository may compute deterministic scores or return no ranking result. It must not fetch Blogger feeds, ingest media, store member records, create candidate IDs or make access decisions.
3. Main validates every returned candidate ID against its authorized input set and reapplies privacy/visibility checks after ranking.
4. Blogger remains the canonical binary host for member-owned public media. D1 stores metadata only; no algorithm output can create or alter a media origin.
5. CDN and Flutter validate playback and feed presentation through Main-owned public APIs.
6. Federation and Community Notes consume only Main-authorized activity/post references. Neither ranking nor this repository may widen audience or visibility.

### Research execution boundary

- Run reproducible offline evaluation on synthetic or explicitly public, privacy-minimized fixtures.
- Keep production credentials, member OAuth grants, private posts, private embeddings and raw user content out of this repository and its CI.
- Do not deploy a ranking API, persistent service, VPS worker, database or feed-ingestion process from this repository.
- The optional Backend worker owns its own strict metadata-only four-hour staging boundary; this repository has no worker lifecycle or hosting responsibility.
- Review AGPL-3.0 obligations before any source reuse, linking, bundling, distribution or deployment.

### Integration acceptance

Prove deterministic ranking for identical inputs; bounded and validated output; ranking quality, diversity and fairness metrics; stable fallback when scoring times out or returns invalid output; no invented candidate IDs; no private-data leakage; and no change to Main-owned authorization, block, mute, moderation or pagination decisions. A green repository build alone is not live ranking acceptance.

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
