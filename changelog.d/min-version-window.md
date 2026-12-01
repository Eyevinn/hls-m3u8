### Fixed

- `CalcMinVersion` and the `EXT-X-VERSION` that `Encode` writes now depend on the segments in the window
  of a live media playlist, so e.g. an `EXT-X-MAP` on its newest segment raises the version to 6
