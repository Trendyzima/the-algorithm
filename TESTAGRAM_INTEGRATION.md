# Testagram ten-node fusion integration boundary

This repository contributes ranking research, deterministic scoring experiments and offline feed-quality evaluation. It is not a separately deployed production service, public ranker API, database or runtime.

## Ten integration nodes (nine core repositories plus one supporting node)

1. **Main — `Trendyzima/blogger-and-GitHub-`:** sole production webapp and runtime; owns candidate retrieval, identity, authorization, blocks/mutes, privacy, moderation, deletion, pagination, final feed policy and ranking execution.
2. **Flutter — `Trendyzima/testagram-flutter-client-`:** native Android client; consumes Main APIs.
3. **API — `Trendyzima/testagram-api`:** OpenAPI, schemas, SDKs and compatibility contracts; no runtime.
4. **Actions Rank — `Trendyzima/actions-rank`:** GitHub Actions orchestration, immutable integration pins and offline evaluation; no product runtime or production ingestion authority.
5. **Federation — `Trendyzima/federation`:** ActivityPub/WebFinger protocol primitives and conformance; Main owns execution and state.
6. **CDN — `Trendyzima/cdn-`:** Blogger-origin media compatibility and playback/range/cache tests; no canonical media store.
7. **Algorithm — this repository:** ranking research and deterministic/offline evaluation only; no standalone production ranker.
8. **Community Notes — `Trendyzima/communitynotes`:** contextual-note methodology and scoring research; Main owns product records and authorization.
9. **Supporting video worker — `Trendyzima/Testagram-backend-`:** optional bounded Blogger video-feed metadata ingestion/injection and staging only. It is not a general backend, ranking service, identity authority or media origin.
10. **Data Centre — `Trendyzima/Testagram-data-centre-`:** supporting data-lifecycle, migration, retention, deletion, recovery, privacy and resource-boundary conformance; no production runtime or data authority.

## Runtime and data ownership

Main supplies only already-authorized candidate IDs and server-derived, privacy-minimized signals to ranking logic. Main remains authoritative for candidate retrieval, member state, follows, blocks, mutes, visibility, moderation, deletion, pagination cursors and final response hydration. This repository must never receive access tokens, email, private messages, raw private content or unrestricted member history.

Ranking output must be a subset of submitted candidate IDs, unique, bounded, finite and explainable with allow-listed reason codes. Main rechecks visibility and authorization after ranking. On invalid output, timeout or unavailable evaluation, Main falls back to its own safe chronological/relevance path. Ranking must never introduce candidates that Main did not authorize.

## Research and offline evaluation

- Keep deterministic ranking algorithms, synthetic fixtures, reproducible experiments and quality metrics here.
- Use privacy-minimized public/synthetic fixtures in GitHub Actions; do not copy private member content into evaluation datasets.
- Keep contributor diversity, freshness, relevance, quality and negative-feedback signals explainable and bounded.
- Review AGPL-3.0 obligations and all third-party licenses before copying or linking code into Main. Documentation in this repository is not approval to deploy a separate ranker.
- Do not deploy a container, server, VPS, public ranking endpoint or second backend from this repository. Do not make production feeds depend on this repository's standalone service experiments.

## Cross-repository media boundary

Each member publishes through their own connected Blogger blog. Blogger remains the durable binary media origin. The optional video-staging worker handles only short-lived metadata manifests, downloads zero video bytes and has a maximum four-hour scratch TTL. It is not part of ranking execution and must not become a general backend.

A green Algorithm repository build proves only local research and evaluation checks; it does not establish production feed acceptance. End-to-end acceptance belongs to Main's API, product authorization and release gates.
