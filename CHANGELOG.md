# Changelog

All notable changes to this project are documented in this file. The format
is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.2] - 2026-12-14

Released as `v0.1.2`.

### Changed

- The documentation of `Filter`, `UniqBy` and `Partition` states which results are nil when empty (`Partition`) and which are not (`Filter`, `UniqBy`), and that `Filter` and `UniqBy` preallocate the input's length. Behavior is unchanged.

## [0.1.1] - 2026-12-09

### Added

- `TryMap` transforms a slice with a function that can fail and stops at the first error.

## [0.1.0] - 2026-12-01

### Added

- Lazy `Seq[T]` with chainable generic methods, eager slice helpers, set operations and map helpers.
- `Seq.Collect` preallocates, cutting allocations for short results from 11 to 5 in `BenchmarkFirstPaidIDs`.
- Benchmarks (`make bench`).
- A Makefile with the development tasks (`make help`).
- Requires Go 1.27 or later.
