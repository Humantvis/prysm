package eip8321

import (
	"testing"

	"github.com/OffchainLabs/prysm/v7/testing/spectest/shared/eip8321/epoch_processing"
	"github.com/OffchainLabs/prysm/v7/testing/spectest/shared/eip8321/fork"
	"github.com/OffchainLabs/prysm/v7/testing/spectest/shared/eip8321/networking"
	"github.com/OffchainLabs/prysm/v7/testing/spectest/shared/eip8321/operations"
	"github.com/OffchainLabs/prysm/v7/testing/spectest/shared/eip8321/sanity"
)

// Gloas/Keccak vectors: see testing/devnet/eip8321-keccak/README.md.

func TestMainnet_Eip8321_Operations_Randao(t *testing.T) {
	operations.RunRandaoTest(t, "mainnet")
}

func TestMainnet_Eip8321_Operations_RandaoCommitmentRegistration(t *testing.T) {
	operations.RunRandaoCommitmentRegistrationTest(t, "mainnet")
}

func TestMainnet_Eip8321_EpochProcessing_PendingRandaoCommitments(t *testing.T) {
	epoch_processing.RunPendingRandaoCommitmentsTests(t, "mainnet")
}

func TestMainnet_Eip8321_EpochProcessing_RandaoMixesReset(t *testing.T) {
	epoch_processing.RunRandaoMixesResetTests(t, "mainnet")
}

func TestMainnet_Eip8321_Fork_UpgradeToEip8321(t *testing.T) {
	fork.RunUpgradeToEip8321(t, "mainnet")
}

func TestMainnet_Eip8321_Operations_ExecutionPayloadBid(t *testing.T) {
	operations.RunExecutionPayloadBidTest(t, "mainnet")
}

func TestMainnet_Eip8321_Networking_GossipRandaoCommitmentRegistration(t *testing.T) {
	networking.RunGossipRandaoCommitmentRegistrationTest(t, "mainnet")
}

func TestMainnet_Eip8321_Sanity_Blocks(t *testing.T) {
	sanity.RunBlockProcessingTest(t, "mainnet", "sanity/blocks/pyspec_tests")
}
