# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Transformations: projects, environments, variables, jobs (with enable, disable and run now),
  runs (rerun, cancel, commands, logs and artifacts), Git accounts and Git Clone SSH keys.

### Fixed

- A `429` waits at least 1 second before its retry. In the last second of its window the gateway
  sends `Retry-After: 0`, and the retries used to run out in that second.
- A `429` error leaves out the quota's bucket when the gateway doesn't name one, instead of
  `on ""`.

## [0.1.0] - 2026-11-05

### Added

- Client for Hevo's API v2: Pipelines, Pipeline objects, jobs, Destinations and connectors, one
  builder per operation.
- Region or base URL, Basic auth, User-Agent and a cap on concurrent calls (default 4).
- Retries on `429` (honouring `Retry-After`, then `X-RateLimit-Reset`) for every method, and on
  `502`/`503`/`504` and network errors for `GET` and `DELETE`.
- `ResponseError` with the API's error code, and the rate-limit quota on a `429`.
