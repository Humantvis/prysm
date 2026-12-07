# Gloas / Keccak validation — 2026-12-06

Tested client code: `b5651aafa0247578e5429dcffc56a7c5951708a8`, based on official Prysm develop `6272efe84ef5af291952f648574fc6efa2abe73c`.

## Code and conformance checks

- 35 affected package test suites passed, including state, block types, transition, storage, RPC, sync, validator client and execution Engine API.
- The pinned Python specification suite passed 123 cases across minimal and mainnet. One upstream fixture, `test_fork_random_large_validator_set[mainnet]`, is skipped because it exceeds the pregenerated signing-key set for that preset.
- Both Prysm EIP-8321 conformance targets passed against the generated Keccak vectors, including the registration-to-reveal block lifecycle.
- Formatting, imports, Gazelle, protobuf/SSZ/mock/log generation and `make build` passed.
- All four mainnet command targets built with Bazel; minimal beacon and validator binaries also built and passed Docker startup/entrypoint checks on AMD64.
- An execution regression test confirms that empty EIP-8321 payload attributes use `engine_forkchoiceUpdatedV4`.
- State JSON exposes the Gloas fields and both RANDAO lists. The spec API exposes the EIP fork and RANDAO parameters. A light-client proof test includes the added EIP body fields and rejects a proof after the reveal changes.

## Live two-node smoke test

Two Prysm beacon/validator pairs, with 64 validators each, used the included Kurtosis profile and Geth execution clients. Both local images carry the tested client commit in their OCI revision label.

| Observation | Result |
| --- | --- |
| Initial consensus fork | Gloas; block 24 API reports `gloas` |
| Gloas network version | `0x80000038` |
| Heze activation | Disabled, epoch `18446744073709551615` |
| EIP activation | Epoch 4, slot 32, version `0xe8322101` |
| Registrations | 128 in slot 33 |
| State at slot 55 | 128 pending, 0 active commitments |
| First hash-chain reveal | Slot 56 |
| State at slot 71 | 128 active, 0 pending commitments |
| Comparison slot | 119 |
| Common block root | `0x53c6147e7d991ff3c226ba73dadd3c9b13255ef837acb0a18dc04c45f0ddf810` |
| Finalized epoch | 12 |
| Execution optimistic | False on both nodes at the comparison slot |
| Missed slots, 32–119 | None |
| Independently verified Keccak links | 64 |

The independent Python checker replayed the block JSON using PyCryptodome's legacy Keccak-256. It checked the commitment preimages, registration activation delay and BLS infinity signature for each hash reveal. The two-node test enclave was removed after evidence collection.

The profile's network fork version intentionally differs from the built-in preset versions (`0xe8322000` / `0xe8322001`). Its package patch also removes inactive Heze-only generator settings before handing the configuration to the Gloas client.

## Cross-client interoperability

Cross-client Gloas/Keccak interoperability remains to be tested with matching client builds and a shared configuration. The two-node run above validates a local Prysm network; the separate image workflow supplies native AMD64/ARM64 builds for further testing.

## Grandine vectors

The Prysm EIP-8321 mainnet suite passed using the published v1.7.0-eip8321.2 archive. The minimal suite passed after replacing only the two activate-and-partial-withdrawal cases with fixtures regenerated from Grandine commit ab56a699242352232ead836432affdb7896b6214 using grandine-withdrawal-fixtures.patch. The original minimal archive fails those two cases because its fixture inserts a validator without the matching empty RANDAO commitment. The updated Kurtosis profile uses 0xe8321038 and still needs a live network run.
