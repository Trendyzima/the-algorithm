# Testagram ranking research and offline evaluation

> **Repository tag: `TESTAGRAM-ALGORITHM`** — research, deterministic ranking components and offline evaluation fixtures. This repository does not host a Testagram production ranking service.

## Production ownership

- `Trendyzima/blogger-and-GitHub-` (Main) owns live candidate retrieval, member identity, authorization, visibility, moderation, feed ordering, pagination and production delivery.
- Main may adopt reviewed deterministic ranking logic only after bounded CPU/memory, privacy, license and fallback review.
- `Trendyzima/actions-rank` runs asynchronous quality evaluation through ephemeral GitHub-hosted Actions. It does not host a runtime or read private member histories.
- `Trendyzima/testagram-api` owns versioned API contracts. Flutter consumes Main's public APIs and never calls this repository directly.
- `Trendyzima/Testagram-backend-` is repository nine and a migration source for owner-reported legacy Instabox responsibilities; it is not the target ranking runtime.
- `Trendyzima/Testagram-data-centre-` remains supporting/legacy pending reconciliation.

## Runtime request flow

1. Main retrieves and authorizes a bounded candidate set under current privacy, follow, block, mute and moderation policy.
2. Main performs live ranking within its approved Cloudflare Worker resource envelope, or uses a safe chronological/relevance fallback.
3. Main validates final visibility and authorization before returning results.
4. Actions Rank evaluates synthetic or explicitly privacy-minimized fixtures asynchronously. Evaluation failure never blocks feeds, authentication, publishing or notifications.

This repository must not be called as a required synchronous production hop. It must not hold service credentials, read product databases, own sessions, authorize candidates, hydrate product records, or return a ranking result that grants access.

## Offline validation

The `testagram-feed/` Go module and its container build are retained for deterministic offline research and regression evaluation only. GitHub Actions may build and test the container on ephemeral hosted runners; it must not publish or deploy a production service image.

```sh
cd testagram-feed
go test -race ./...
```

The container build workflow is explicitly offline validation only. Do not deploy the image to a VPS, Docker host, InstaBox machine, Cloudflare Worker, or any other product runtime.

## Resource and failure policy

- Bound candidate batch size, request payloads, algorithm complexity, runtime duration and memory in every benchmark.
- Prefer deterministic, reproducible fixtures; record benchmark inputs and version metadata without member identifiers or private post content.
- No queue, persistent state, database, object storage, background daemon or machine-control API belongs here.
- Ranking experiments must be feature-gated and must not change live ordering until Main owns the implementation and regression coverage.
- If a ranking experiment is slow, unavailable or produces invalid IDs, Main's safe fallback remains authoritative.

## Nine-repository ownership

1. `Trendyzima/blogger-and-GitHub-` — Main production webapp, Cloudflare Worker/Pages/D1, identity, authorization, APIs, feeds, media lifecycle and release authority.
2. `Trendyzima/testagram-flutter-client-` — Android client; consumes reviewed Main APIs.
3. `Trendyzima/testagram-api` — OpenAPI, schemas, SDKs, route governance and compatibility.
4. `Trendyzima/actions-rank` — GitHub Actions orchestration and offline evaluation.
5. `Trendyzima/federation` — ActivityPub/WebFinger protocol primitives; Main owns production routes and state.
6. `Trendyzima/cdn-` — Blogger-origin media compatibility fixtures; no storage origin or byte proxy.
7. This repository — ranking research and deterministic offline evaluation.
8. `Trendyzima/communitynotes` — community-note scoring research; Main owns records and authorization.
9. `Trendyzima/Testagram-backend-` — legacy backend source and owner-reported current Instabox workload to inventory and migrate; not a target runtime.

The nine repositories form one product; they are not nine independently deployed services.

## Licensing

This repository contains AGPL-3.0 material. Do not copy, link, adapt, or deploy source into Main or another production component until the applicable AGPL source-offer and network-copyleft obligations have been reviewed and accepted. Preserve notices and source provenance in any permitted evaluation use.