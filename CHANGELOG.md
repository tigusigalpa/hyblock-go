# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-17

### Added

- Initial Hyblock Capital API v2 client with `x-api-key` authentication.
- Typed methods, request parameters, and response models for all 123 endpoints documented in the embedded OpenAPI pages.
- Client-side token-bucket rate limiter with Free, Advanced, and Professional plan presets.
- Context-aware retries with exponential backoff, jitter, and `Retry-After` support for HTTP 429, 500, 502, 503, and 504.
- Typed `APIError`, `RateLimitError`, and `PlanError` handling.
- Generic `Pages`/`FetchAll` pagination helpers and `FetchAllOpenInterest` convenience method.
- Catalog, data-availability, endpoint-info, and health-check support.
- Deprecated anchored-endpoint compatibility wrappers using the official `advanceFilter=anchor_*` replacements.
- Runnable examples for basic usage, open interest pagination, and liquidation heatmap.
