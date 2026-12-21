# Testagram integration boundary

This repository is the ranking research and deterministic evaluation component in Testagram's eight-repository architecture. It is not a separately deployed production service.

The eight repositories are:
1. `Trendyzima/blogger-and-GitHub-` — sole production runtime, candidate retrieval, authorization, feed policy and final ranking execution.
2. `Trendyzima/testagram-flutter-client-` — native client.
3. `Trendyzima/testagram-api` — canonical API contracts and SDKs.
4. `Trendyzima/actions-rank` — GitHub Actions CI and offline evaluation.
5. `Trendyzima/federation` — protocol primitives.
6. `Trendyzima/cdn-` — Blogger media compatibility.
7. `Trendyzima/the-algorithm` — ranking research (this repository).
8. `Trendyzima/communitynotes` — community context and note evaluation.

## Runtime boundary
The legacy standalone Docker/private-network service model is not part of the approved architecture. Do not deploy a container, server, VPS, public ranking endpoint or second backend. Extract only bounded, deterministic ranking logic and tests for integration into Main's existing Cloudflare Worker environment. If a component cannot run within Worker limits, keep it offline in GitHub Actions and do not make production feeds depend on it.

Main supplies already-authorized candidates and applies blocks, mutes, privacy, moderation, deletion, pagination and final authorization. Ranker output must be a subset of submitted IDs, unique, bounded, finite and explainable with allow-listed reason codes. On invalid output, timeout or unavailable evaluation, Main falls back safely to its own chronological/relevance path. Never send private member history, tokens, email or private content to this repository's evaluation workflows.
