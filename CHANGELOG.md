# Changelog

Notable changes to `go-archive`. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.4] - 2026-12-26

### Fixed

- A 7z whose header the reader refuses reports `ErrMalformed` again; it was returned as an untyped error.

## [0.3.3] - 2026-12-15

### Changed

- Dependencies updated (klauspost/compress v1.21.0, others); no API or behavior change.

## [0.3.2] - 2026-11-21

### Fixed

- A v7 tar is no longer recognized as tar.
- A zip with a decoy end record after the real one no longer skips the entry-count precheck.
- A zip central directory over 1 KiB per allowed entry is refused, and the directory is bounded by the records read, not the end record's declared size.
- A huge entry cap no longer wraps the stream budget negative, and tar header overhead is granted per header read, not per entry cap.
- Path segments with invalid UTF-8 are rejected.
- RAR: a corrupt PPM stream returns `ErrCorruptPPM` instead of panicking, a block header that fails to decode returns an error, and the PPM update search is bounded.

## [0.3.1] - 2026-11-12

### Fixed

- A zip whose end record points the central directory at a decoy is refused: a full record has to sit at the offset before it is trusted.
- A RAR that encrypts its headers returns `ErrEncrypted` instead of a generic format error.
- RAR5 file hashes (BLAKE2sp) are parsed and checked, so a corrupted entry fails instead of extracting.
- A RAR VM filter that writes outside its range returns an error.
- Names that differ only in invalid UTF-8 still collide, and each name prefix is folded into a digest so long paths compare cheaply.

## [0.3.0] - 2026-11-08

### Added

- `Clean` turns any string into a path segment Windows stores as written.

## [0.2.2] - 2026-11-07

### Fixed

- The same code as 0.2.1, released again: 0.2.1's tag moved after the Go module proxy had cached it, so `go get` from the proxy and from GitHub disagreed on its checksum. Use 0.2.2.

## [0.2.1] - 2026-11-07

### Fixed

- A zip whose end record understates its central directory no longer slips past the entry cap: the records are counted before `archive/zip` builds them. `DeclaredSize` honours the cap too.
- The case-collision check folds names as a case-insensitive file system does (ς and σ, ſ and s), not with `strings.ToLower`.
- `DeclaredSize` bounds the solid RAR entries it skips, so a RAR claiming terabytes is refused.
- A zip central directory over the cap is refused before it is parsed.
- `MaxEntries` decides a 7z's entry count.

## [0.2.0] - 2026-10-29

### Added

- `Extensions`, `HasExtension`, `StripExtension` and `IsStream` name the file endings of the formats read, for pickers, upload filters and naming the folder an archive unpacks into.
- `IsMediaType` reports whether a `Content-Type` names a format this package reads, including the types `gh release upload` and shared-mime-info give tarballs. `application/octet-stream` is not one.
- `ExtractFunc` walks an archive under `Extract`'s admission rules and hands each entry to a callback instead of writing it, for in-memory or non-filesystem sinks. The bytes the callback reads count against the caps.
- `Options.CaseSensitive` turns off the case-collision check for a sink that keeps names differing only by case apart; an exact duplicate is still refused.
- `ExtractReader` extracts RAR and the stream formats from an `io.Reader` with no random access and no known size, such as an HTTP body. A body that ends before its format shows fails as `io.ErrUnexpectedEOF`.

### Changed

- `baseName` no longer drops a `~~` prefix: a bare stream's file is named from the whole `baseName`, less one stream suffix. A caller with its own prefix convention cuts it first.

### Fixed

- An empty tar named `.tbz` lists and extracts as zero entries, like the other tar endings.

## [0.1.1] - 2026-10-29

### Changed

- The copyright holder is Rethunk.Tech, LLC.

### Fixed

- An empty tar, only its end marker, lists and extracts as zero entries instead of `ErrUnsupportedFormat`, bare or inside a stream, when its name says tar.
- `NOTICE` carries the BSD 2-Clause licence of the vendored rardecode, which binaries built with this module must reproduce.

## [0.1.0] - 2026-10-28

### Added

- `Extract` reads zip, RAR 4, RAR 5, 7z, tar, and gzip, xz, lzma, zstd, bzip2 or lz4 alone or
  around a tar, writing through a caller-supplied `*os.Root`. Zip entries may be stored, Deflate,
  bzip2, LZMA, xz or zstd.
- `Lister` walks any of those formats forward-only for callers that want names and sizes without
  extraction policy, bounded by `ListerOptions.MaxEntryBytes`.
- `DeclaredSize` sums the sizes an archive's headers declare, bounded so a crafted RAR window cannot
  force the allocation its header names.
- `ErrDecoderMemory` reports an archive whose decoder would need more than 256 MiB: a 7z or RAR
  dictionary, or a zstd window. It is not `ErrMalformed`, because such an archive is valid.
- RAR is read through a vendored rardecode that decodes a skipped solid file only to its declared
  size, refusing one that runs past it as `ErrMalformed`.
- `RecoverMalformed` turns a panic in a format reader into `ErrMalformed`, so a crafted download
  fails its item instead of ending the process.
- `WindowsSegment` reports whether a path segment is a name Windows stores as written, and
  `Options.Segment` replaces it when the destination platform differs.

[Unreleased]: https://github.com/Rethunk-Tech/go-archive/compare/v0.3.2...HEAD
[0.3.2]: https://github.com/Rethunk-Tech/go-archive/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/Rethunk-Tech/go-archive/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/Rethunk-Tech/go-archive/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/Rethunk-Tech/go-archive/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/Rethunk-Tech/go-archive/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/Rethunk-Tech/go-archive/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/Rethunk-Tech/go-archive/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/Rethunk-Tech/go-archive/releases/tag/v0.1.0
