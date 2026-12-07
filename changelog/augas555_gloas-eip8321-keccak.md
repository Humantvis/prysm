### Added

- Add a course EIP-8321 feature fork directly after Gloas, with Keccak-256 RANDAO hash chains, commitment registrations, validator persistence, RPC and gossip support.
- Preserve the current Gloas state and block fields across the upgrade and provide a pinned specification patch for generating both presets' Keccak test vectors.
- Add a separate AMD64/ARM64 image workflow using `eip8321-keccak-minimal` tags.
