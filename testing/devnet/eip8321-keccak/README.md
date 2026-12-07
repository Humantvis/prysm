# Task 3: Gloas + EIP-8321 with Keccak-256

This feature uses **legacy Keccak-256**, as requested for the course. Keccak-256, SHA3-256 and SHA-256 produce different outputs. Ethereum's existing SSZ SHA-256 calculations remain unchanged.

The feature fork upgrades **Gloas directly**, preserving its state and block fields. It does not activate Heze or FOCIL. RANDAO commitments and reveals use the existing `HASH_CHAIN_RANDAO` domain separation string with Keccak-256; registration signatures use domain `0x11000000`.

## Source pins

- Prysm base: `OffchainLabs/prysm` develop commit `6272efe84ef5af291952f648574fc6efa2abe73c`.
- Consensus specifications base: `ethereum/consensus-specs` commit `02c6914d339734be9aacc6c1cb627970b27c4cd4`.
- The EIP feature was ported from consensus-specs commit `460fd37c3a58f6baf8a9a285d2adf71c4f818929` and adapted by the included `consensus-specs.patch`.

These are course feature specifications, not an upstream release of Keccak EIP-8321. The default fork versions are `0xe8321000` (mainnet preset) and `0xe8321001` (minimal preset). All clients in an interoperability network must share the same explicit version, activation epoch, presets and protocol rules.

## Generate the vectors

From a new directory, with Git, Python 3.13 and `uv` installed:

```bash
git -c core.autocrlf=false clone https://github.com/ethereum/consensus-specs.git consensus-specs
git -C consensus-specs checkout --detach 02c6914d339734be9aacc6c1cb627970b27c4cd4
git -C consensus-specs apply --check /absolute/path/to/consensus-specs.patch
git -C consensus-specs apply /absolute/path/to/consensus-specs.patch
cd consensus-specs
uv sync --extra test
uv run python -m pysetup.generate_specs --all-forks
uv run pytest -n 2 --dist=worksteal --fork=eip8321 \
  --preset=minimal --preset=mainnet --reftests --reftests-output=/absolute/path/to/reftests \
  tests/core/pyspec/eth_consensus_specs/test/eip8321 \
  tests/core/pyspec/eth_consensus_specs/test/phase0/epoch_processing/test_process_randao_mixes_reset.py \
  tests/core/pyspec/eth_consensus_specs/test/gloas/block_processing/test_process_execution_payload_bid.py
```

Use a fresh checkout: applying the patch twice fails. The output contains `minimal/eip8321` and `mainnet/eip8321`.

From the Prysm repository, run both explicit vector targets:

```bash
bazel test \
  //testing/spectest/minimal/eip8321:go_default_test \
  //testing/spectest/mainnet/eip8321:go_default_test \
  --repo_env=CONSENSUS_SPEC_TESTS_DIR=/absolute/path/to/reftests \
  --test_output=errors --keep_going
```

This local vector tree supplies the Task 3 EIP tests only. Use the normal upstream vector archive for tests of other forks.

See [Grandine vectors in VALIDATION.md](VALIDATION.md#grandine-vectors) for the shared archive test results and the two-fixture generator patch.

## Images and interoperability

Keep the existing Heze/BLAKE3 `eip8321-minimal` images unchanged. Task 3 requires separately tagged images and a Gloas-based network configuration. Both the beacon node and validator must use the new implementation. The validator needs its beacon REST endpoint and `--beacon-rpc-provider=<beacon-service>:4000` for gRPC.

Passing local tests or running two Prysm nodes does not establish interoperability with another client. That requires matching Task 3 builds of the other clients, validators assigned to each client, agreement on block roots and continued finalization after the fork and hash-chain activation.

## Two-node local smoke test

The included profile has two Prysm beacon/validator pairs, 64 validators each, and Geth execution clients. Genesis starts in Gloas, EIP-8321 activates at epoch 4 with network version `0xe8321038`, and Heze stays disabled. The network version is distinct from the built-in preset versions. The Geth image supports the required development Engine API; its image tag does not select the active consensus fork.

Requirements: Docker Desktop with Linux containers, Git and Kurtosis. The PowerShell scripts accept `-KurtosisPath` for an installed CLI; the local workspace fallback is `.tools/kurtosis-1.23/kurtosis.exe`. Package preparation uses a separate `ethereum-package-task3` checkout at `5795b77e65235ad223d4d3b413b2739190bf60cc`, patched with this folder's `ethereum-package.patch`.

On Windows, `Start.ps1` uses and removes a temporary copy when the workspace path contains spaces, avoiding a Kurtosis local-package upload issue.

From the Prysm repository root, after the new images have been published:

```powershell
docker pull ghcr.io/humantvis/prysm-beacon:eip8321-keccak-minimal
docker pull ghcr.io/humantvis/prysm-validator:eip8321-keccak-minimal
./testing/devnet/eip8321-keccak/Start.ps1
./testing/devnet/eip8321-keccak/Status.ps1
```

Once the chain has progressed past epoch 7 and finalized an epoch after the fork, collect evidence and independently verify the hash links. The Python checker requires the dependency in `requirements.txt` in your Python environment.

```powershell
$evidence = Join-Path $env:TEMP ('prysm-keccak-' + (Get-Date -Format yyyyMMdd-HHmmss))
./testing/devnet/eip8321-keccak/Collect-Evidence.ps1 -OutputPath $evidence
python ./testing/devnet/eip8321-keccak/verify_hash_chain.py $evidence
```

`Status.ps1` shows both heads, block roots, fork versions, finality and execution status. `Collect-Evidence.ps1` checks agreement at a common slot and saves block JSON, registrations and reveals. The Python checker uses PyCryptodome's Keccak-256 independently of Prysm, checking registration activation delays, successive commitment preimages and the BLS infinity signature used with hash reveals.

Stop the named test network, or remove that network's containers and artifacts:

```powershell
./testing/devnet/eip8321-keccak/Stop.ps1
./testing/devnet/eip8321-keccak/Stop.ps1 -Remove
```

The removal command targets the `bct-eip8321-keccak` Kurtosis enclave only.
