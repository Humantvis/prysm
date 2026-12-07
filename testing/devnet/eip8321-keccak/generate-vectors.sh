#!/usr/bin/env bash
set -euo pipefail
recipe=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
specs=${SPEC_SOURCE_DIR:?Set SPEC_SOURCE_DIR to a new checkout directory}
vectors=${SPEC_VECTORS_DIR:?Set SPEC_VECTORS_DIR to an absolute output directory}
case "$vectors" in /*) ;; *) echo 'SPEC_VECTORS_DIR must be absolute' >&2; exit 1 ;; esac
if [[ -e "$specs" ]]; then
  echo 'SPEC_SOURCE_DIR already exists; choose a fresh directory' >&2
  exit 1
fi
git init "$specs"
git -C "$specs" remote add origin https://github.com/ethereum/consensus-specs.git
git -C "$specs" -c core.autocrlf=false fetch --depth=1 origin 02c6914d339734be9aacc6c1cb627970b27c4cd4
git -C "$specs" -c core.autocrlf=false checkout --detach FETCH_HEAD
git -C "$specs" apply --check "$recipe/consensus-specs.patch"
git -C "$specs" apply "$recipe/consensus-specs.patch"
cd "$specs"
uv sync --locked --extra test
uv run python -m pysetup.generate_specs --all-forks
mkdir -p "$vectors"
uv run pytest -n 2 --dist=worksteal --fork=eip8321 \
  --preset=minimal --preset=mainnet --reftests --reftests-output="$vectors" \
  --junitxml="$vectors/keccak-results.xml" \
  tests/core/pyspec/eth_consensus_specs/test/eip8321 \
  tests/core/pyspec/eth_consensus_specs/test/phase0/epoch_processing/test_process_randao_mixes_reset.py \
  tests/core/pyspec/eth_consensus_specs/test/gloas/block_processing/test_process_execution_payload_bid.py
