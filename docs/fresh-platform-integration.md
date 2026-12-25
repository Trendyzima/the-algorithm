# Testagram Algorithm integration boundary

Trendyzima/blogger-and-GitHub- Main Worker and Cloudflare D1 are the sole identity, session, authorization and canonical product-data authority. Algorithm is an offline ranking research and evaluation repository; it is not a production service and does not authenticate users or query a product database.

Algorithm receives only Backend-authorized candidate batches. It never receives user credentials, provider credentials, raw identity evidence, or unrestricted product records. It does not query identity or product databases, accept browser requests, or make authorization decisions.

Main applies blocks, visibility, moderation, privacy and follow rules before ranking, then rechecks current authorization before returning a feed. Algorithm may reorder only opaque IDs and bounded non-sensitive ranking metadata supplied by Main. It never receives or fetches Blogger media binaries, OAuth credentials, private content or raw identity evidence. Blogger remains the media binary origin; Cloudflare D1 remains the metadata authority. No independent API, database or media origin is permitted.


## Blogger media and Cloudflare metadata boundary

Ranking is metadata-only. Main supplies already-authorized post IDs and bounded ranking features; this repository never downloads, stores, transforms or serves image/video bytes. Media references remain member-owned Blogger URLs, while ownership, visibility and lifecycle metadata remain in Main's Cloudflare D1. Ranking failure must not block Blogger publishing or direct Blogger playback.
