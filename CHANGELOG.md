# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.1.0] - 2026-12-18

### Added

- Spec-driven endpoint contract tests and regression tests for the client and pagination.
- Opt-in live API smoke test (not enabled in the ordinary test suite).
- Codecov coverage reporting, CodeQL security scanning, and Dependabot configuration.

### Changed

- Enhanced GitHub Actions CI with Go 1.22 and stable Go testing, race detection, and coverage reports.
- Expanded the README with practical market data, historical pagination, concurrent collection, and mock API testing examples.
- Updated the repository banner, status badges, and SDK version.
- Reject pagination with per-request normalization to avoid combining incompatible normalized values.

### Fixed

- Prevent API-key disclosure on cross-origin HTTP redirects and avoid logging query values.
- Apply the default HTTP timeout when a supplied HTTP client has no timeout.
- Request plain text for the health check and JSON for typed data endpoints.
- Guard retry delay calculations against overflow and handle canceled rate-limit waits.
- Reject invalid successful JSON responses instead of returning empty results.
- Validate pagination ordering, range, uniqueness, and progress before delivering pages; isolate the cursor from callback mutations and handle short pages safely.
- Reject blank required parameters, invalid non-finite OIDV and malformed bucket values; classify local parameter errors consistently with API invalid-input errors.
- Improve required-plan detection when an error mentions the current subscription plan.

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
