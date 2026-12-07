package structs

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/OffchainLabs/prysm/v7/consensus-types/blocks"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/testing/require"
	"github.com/OffchainLabs/prysm/v7/testing/util"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

func TestEip8321BlockJSON(t *testing.T) {
	pb := util.NewBeaconBlockEip8321()
	pb.Block.Slot = 32
	pb.Block.Body.Eth1Data.DepositCount = 42
	pb.Block.Body.HashChainReveal[0] = 42
	pb.Block.Body.RandaoCommitmentRegistrations = []*ethpb.SignedRandaoCommitmentRegistration{{
		Message: &ethpb.RandaoCommitmentRegistration{ValidatorIndex: 7, Commitment: make([]byte, 32)}, Signature: make([]byte, 96),
	}}
	blk, err := blocks.NewSignedBeaconBlock(pb)
	require.NoError(t, err)
	converted, err := SignedBeaconBlockMessageJsoner(blk)
	require.NoError(t, err)
	data, err := converted.MessageRawJson()
	require.NoError(t, err)
	var decoded BeaconBlockEip8321
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Equal(t, "32", decoded.Slot)
	require.Equal(t, hexutil.Encode(pb.Block.Body.HashChainReveal), decoded.Body.HashChainReveal)
	require.Equal(t, 1, len(decoded.Body.RandaoCommitmentRegistrations))
	require.Equal(t, "7", decoded.Body.RandaoCommitmentRegistrations[0].Message.ValidatorIndex)
	require.Equal(t, hexutil.Encode(pb.Block.Body.SignedExecutionPayloadBid.Message.ParentBlockHash), decoded.Body.SignedExecutionPayloadBid.Message.ParentBlockHash)
	require.Equal(t, "42", decoded.Body.Eth1Data.DepositCount)
	require.Equal(t, false, strings.Contains(string(data), "inclusion_list_bits"))
}

func TestEip8321StateJSON(t *testing.T) {
	st, err := util.NewBeaconStateEip8321(func(pb *ethpb.BeaconStateGloas) error {
		pb.Validators = []*ethpb.Validator{{PublicKey: make([]byte, 48), WithdrawalCredentials: make([]byte, 32)}}
		pb.Balances = []uint64{32_000_000_000}
		pb.Eth1Data.DepositCount = 42
		return nil
	})
	require.NoError(t, err)
	commitment := [32]byte{7}
	require.NoError(t, st.UpdateRandaoCommitmentAtIndex(0, commitment))
	require.NoError(t, st.SetPendingRandaoCommitments([]*ethpb.PendingRandaoCommitment{{
		ValidatorIndex: 0, Commitment: commitment[:], ActivationEpoch: 9,
	}}))
	converted, err := BeaconStateEip8321FromConsensus(st)
	require.NoError(t, err)
	encoded, err := json.Marshal(converted)
	require.NoError(t, err)
	var decoded BeaconStateEip8321
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.Equal(t, "42", decoded.Eth1Data.DepositCount)
	require.DeepEqual(t, []string{hexutil.Encode(commitment[:])}, decoded.RandaoCommitments)
	require.Equal(t, 1, len(decoded.PendingRandaoCommitments))
	require.Equal(t, "0", decoded.PendingRandaoCommitments[0].ValidatorIndex)
	require.Equal(t, "9", decoded.PendingRandaoCommitments[0].ActivationEpoch)
	require.Equal(t, hexutil.Encode(commitment[:]), decoded.PendingRandaoCommitments[0].Commitment)
}
