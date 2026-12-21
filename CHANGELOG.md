# Changelog

All notable changes to `github.com/slayer-engine/lustre` are recorded here.

## Unreleased

The first release: what slayer's GoGPU front-ends share, in one place.

- **Controls and layout (`lustre`).** Controls, hit-testing, hover diffing,
  DPI coordinate conversion, drag smoothing and title throttling, with no
  GPU and no scene in the root package.
- **Controls from a schema (`lustre/assessadapter`).** `FromSpecDescriptor`
  makes controls from a scrith `assess.SpecDescriptor`, in its own package
  so the root does not need scrith.
- **Overlay (`lustre/overlay`).** An alpha-blended, anti-aliased RGBA
  surface with rounded rectangles and SF Pro and Mono text.
- **Tests.** Every control `FromSpecDescriptor` makes, and everything the
  overlay draws on the processor. The GPU pipeline and face loading are not
  under test.
- **Dependencies.** scrith v0.2.3, with no replace to a sibling folder.
