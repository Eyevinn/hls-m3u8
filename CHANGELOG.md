# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

Changes since the latest release are listed in [changelog.d](changelog.d/).

## [v0.7.0] 2026-12-01

### Added

- `MediaPlaylist.AllSegments` returns an iterator over all segments, oldest first, that allocates
  nothing (PR #110)
- `MediaSegment.SCTE35CueIn` and `MediaPlaylist.SetSCTE35CueIn` support an `EXT-X-CUE-IN` and an
  `EXT-X-CUE-OUT` on the same segment, for back-to-back breaks (PR #100)
- `MediaPlaylist.TrailingDateRanges` and `AppendTrailingDateRange` handle SCTE-35 `EXT-X-DATERANGE`
  tags after the last segment, which no longer make decoding fail (PR #89)
- `ListType` constant `UNKNOWN`, returned by `Decode`, `DecodeFrom` and `DecodeWith` when the
  playlist type is not known (PR #99)

### Changed

- Go 1.24 is the minimum Go version (PR #110)
- `Encode` raises `EXT-X-VERSION` to the minimum that the written segments and tags require, as
  `CalcMinVersion` reports, so `SetVersion` sets a floor (issue #95, PR #110)
- `DecodeFrom` and `DecodeWith` read an `io.Reader` line by line, using less memory, and stop at the
  first error in strict mode. `ErrExtM3UAbsent` comes with the detected playlist type (PR #99)
- `EXT-X-BYTERANGE` omits its offset only for a sub-range that continues the previous one of the
  same resource, and `EXT-X-PART` always writes the offset of its `BYTERANGE` (PR #86, PR #93)

### Deprecated

- `ErrDanglingSCTE35DateRange` is no longer returned (PR #89)

### Fixed

- Encoding a live media playlist whose ring buffer has wrapped, e.g. after `capacity` calls to
  `Slide`, no longer panics (PR #91)
- `EXT-X-MEDIA-SEQUENCE` is the sequence number of the first segment written, not of the oldest
  one, in a live media playlist with more segments than `winsize` (PR #91)
- `Encode` no longer changes the playlist, so repeated calls keep the head pointer and all
  `EXT-X-PART` tags (PR #90, PR #91)
- Expired partial segments are removed also when a full segment is appended, and no longer
  reported by `IsSegmentReady` (PR #91)
- `Encode` and `String` no longer return stale output after `Set*` and `Append*` methods change an
  encoded playlist, and repeated `Close` calls write one `EXT-X-ENDLIST` (PR #94)
- Omitted offsets in `EXT-X-BYTERANGE` and `EXT-X-PART` are decoded to absolute `Offset` values,
  and reported in strict mode when no sub-range of the same resource precedes them (PR #93)
- `Decode`, `DecodeFrom` and `DecodeWith` release the unused master or media playlist to its pool,
  so decoding a master playlist uses about a third of the memory (issue #97)
- `CalculateTargetDuration` finds the longest segment also when the playlist is full, instead of
  returning 1 (PR #110)

## [v0.6.5] 2026-06-10

### Fixed
- Quote byte ranges when used as attributes in `EXT-X-MAP` and `EXT-X-PART` (PR #80)
- Enforce that the calculated/written `EXT-X-TARGETDURATION` value is at least 1, as required since rfc8216bis-20

### Chore

- Verified alignment with rfc8216bis-22 (no new tags, attributes, or version rules vs. -19)

## [v0.6.4] 2026-02-12
### Fixed
- Remove uses of regex to improve performance (PR #73)

## [v0.6.3] 2026-01-27

### Fixed
- Support parsing `EXT-X-CUE` tags with a `DURATION` attribute (PR #74)

## [v0.6.2] 2025-12-19

### Fixed

- Better pooling of segments when decoding. Released by ReleasePlaylist (PR #70)

## [v0.6.1] 2025-10-28

### Added

- Reduced memory allocations using sync.Pool for playlists
- More documentation of examples

### Fixed

- Wrap-around bug in segment order returned from GetAllSegments (Issue #65)

## [v0.6.0] 2025-06-18
### ⚠️ Breaking changes ⚠️
- `Alternative.Channels` changed from `string` to `*Channels`.
### Added
- Support for `INSTREAM-ID` for non-CC tracks.
- Support for new `CHANNELS` parameters (spatial audio identifiers and channel usage indicators).

### Chore
- Verify support for preload date ranges.

## [v0.5.4] 2025-06-03
### Added
Support for setting skippedsegments on a MediaPlaylist

## [v0.5.3] 2025-06-02

### Fixed
- Calculate skips based on amount of segments rather than target duration (#46)

## [v0.5.2] 2025-05-08

### Fixed

- SCTE decoding state is now decoupled from daterange decoding, fixing an issue where segments with CUE and DATERANGE tags lost the data from one whike retaining data from the other.

## [v0.5.1] 2025-04-24

### Fixed

- EXT-X-DISCONTINUITY is now written before other segment-level tags to ensure that no information is lost to players

## [v0.5.0] 2025-04-23

### ⚠️ Breaking changes ⚠️

- Now requires go 1.21 or newer.
- MediaPlaylist.Key changed to MediaPlaylist.Keys, is now []Key instead of *Key.
- MediaSegment.Key changed to MediaPlaylist.Keys, is now []Key instead of *Key.

### Added

- Support for multiple Keys on media playlist level
- Support for multiple EXT-X-KEY tags per segment

### Chore

- Bumped minimum go version to 1.21


## [v0.4.0] 2025-03-11

### Added

- EncodeWithSkip() to media playlist
- EXT-X-PART support
- EXT-X-PART-INF support
- EXT-X-SERVER-CONTROL support
- EXT-X-PRELOAD-HINT support
- EXT-X-SKIP support
- EXT-X-GAP support
- EXT-X-SESSION-KEY support
- EXT-X-CONTENT-STEERING support
- EXT-X-START to master playlist
- SetWritePrecision() and WritePrecision() methods to set the number of decimal places for floating point numbers

### Fixed

- EXT-X-START was not written for negative values
- EXT-X-MAP is written when changed

### Chore

- Refactored EXT-X-DEFINE and EXT-X-MAP parsing and writing

## [v0.3.0] 2025-01-14

### Added

- Support for multiple EXT-X-DATERANGE tags in a media playlist
- SCTE-35 EXT-X-DATERANGE tags are attached to current segment
- MediaPlaylist.SCTE35Syntax() method
- SCTE35Syntax has String() method
- EXT-X-DEFINE support in both master and media playlists
- EXT-X-SESSION-DATA support

### Changed

- EXT-X-DATERANGE for SCTE-35 are stored as slice in Segment
- SCTE35Syntax type has a new default SCTE35_NONE

## [v0.2.0] 2025-01-07

### Changed

- FORCED and AUTOSELECT types changed from string to bool
- Removed SUBTITLES from EXT-X-MEDIA since not in [rfc8216bis-16][rfc8216-bis]
- Changed tests to use matryer.is for conciseness
- Improved documentation
- TargetDuration is now an uint
- PROGRAM-ID parameter is obsolete from version 6. Changed from uin32 to *int.
- Only remove quotes on Quoted-String parameters, and not in general.

### Added

- Complete list of EXT-X-MEDIA attributes: ASSOC-LANGUAGE, STABLE-RENDITION-ID, INSTREAM-ID, BIT-DEPTH, SAMPLE-RATE
- GetAllAlternatives() method to MasterPlaylist
- Improved playlist type detection
- Support for SCTE-35 signaling using EXT-X-DATERANGE (following [rfc8216-bis][rfc8216-bis])
- Support for full EXT-X-DATERANGE parsing and writing
- TARGETDURATION calculation depends on HLS version
- New function CalculateTargetDuration
- New method MediaPlaylist.SetTargetDuration that sets and locks the value
- Full parsing and rendering of EXT-X-STREAM-INF parameters
- FUll parsing and writing of EXT-X-I-FRAME-STREAM-INF parameters
- EXT-X-ALLOW-CACHE support in MediaPlaylist (obsolete since version 7)

### Fixed

- Renditions were not properly distributed to Variants
- EXT-X-KEY was written twice before first segment
- FORCED attribute had quotes

### Removed

- Removed HLSv2 support (integer EXTINF durations)

## v0.1.0 - cleaned grafov/m3u8 code

### Changed

The following changes are wrt to initial copy of [grafov/m3u8][grafov] files:

- code changes to pass linting including Example names
- made errors more consistent and more verbose
- removed all Widevine-specific HLS extensions (obsolete)

### Added

- initial version of the repo

[Unreleased]: https://github.com/Eyevinn/hls-m3u8/compare/v0.7.0...HEAD
[v0.7.0]: https://github.com/Eyevinn/hls-m3u8/compare/v0.6.5...v0.7.0
[v0.6.5]: https://github.com/Eyevinn/hls-m3u8/compare/v0.6.4...v0.6.5
[v0.6.4]: https://github.com/Eyevinn/hls-m3u8/compare/v0.6.3...v0.6.4
[v0.6.3]: https://github.com/Eyevinn/hls-m3u8/compare/v0.6.2...v0.6.3
[v0.6.2]: https://github.com/Eyevinn/hls-m3u8/compare/v0.6.1...v0.6.2
[v0.6.1]: https://github.com/Eyevinn/hls-m3u8/compare/v0.6.0...v0.6.1
[v0.6.0]: https://github.com/Eyevinn/hls-m3u8/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/Eyevinn/hls-m3u8/compare/v0.4.0...v0.5.0
[v0.4.0]: https://github.com/Eyevinn/hls-m3u8/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/Eyevinn/hls-m3u8/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/Eyevinn/hls-m3u8/compare/v0.1.0...v0.2.0
[grafov]: https://github.com/grafov/m3u8
[rfc8216bis-16]: https://datatracker.ietf.org/doc/html/draft-pantos-hls-rfc8216bis-16
