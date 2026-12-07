package structs

import (
	"encoding/json"
	"fmt"
	"strconv"

	beaconstate "github.com/OffchainLabs/prysm/v7/beacon-chain/state"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type RandaoCommitmentRegistration struct {
	ValidatorIndex string `json:"validator_index"`
	Commitment     string `json:"commitment"`
}

type SignedRandaoCommitmentRegistration struct {
	Message   *RandaoCommitmentRegistration `json:"message"`
	Signature string                        `json:"signature"`
}

type PendingRandaoCommitment struct {
	ValidatorIndex  string `json:"validator_index"`
	Commitment      string `json:"commitment"`
	ActivationEpoch string `json:"activation_epoch"`
}

type BeaconStateEip8321 struct {
	BeaconStateGloas
	RandaoCommitments        []string                   `json:"randao_commitments"`
	PendingRandaoCommitments []*PendingRandaoCommitment `json:"pending_randao_commitments"`
}

func BeaconStateEip8321FromConsensus(st beaconstate.BeaconState) (*BeaconStateEip8321, error) {
	base, err := BeaconStateGloasFromConsensus(st)
	if err != nil {
		return nil, err
	}
	commitments, err := st.RandaoCommitments()
	if err != nil {
		return nil, err
	}
	pending, err := st.PendingRandaoCommitments()
	if err != nil {
		return nil, err
	}
	result := &BeaconStateEip8321{
		BeaconStateGloas:         *base,
		RandaoCommitments:        make([]string, len(commitments)),
		PendingRandaoCommitments: make([]*PendingRandaoCommitment, len(pending)),
	}
	for i, commitment := range commitments {
		result.RandaoCommitments[i] = hexutil.Encode(commitment)
	}
	for i, entry := range pending {
		if entry == nil {
			return nil, fmt.Errorf("nil pending RANDAO commitment at index %d", i)
		}
		result.PendingRandaoCommitments[i] = &PendingRandaoCommitment{
			ValidatorIndex:  strconv.FormatUint(uint64(entry.ValidatorIndex), 10),
			Commitment:      hexutil.Encode(entry.Commitment),
			ActivationEpoch: strconv.FormatUint(uint64(entry.ActivationEpoch), 10),
		}
	}
	return result, nil
}

type BeaconBlockBodyEip8321 struct {
	BeaconBlockBodyGloas
	HashChainReveal               string                                `json:"hash_chain_reveal"`
	RandaoCommitmentRegistrations []*SignedRandaoCommitmentRegistration `json:"randao_commitment_registrations"`
}

type BeaconBlockEip8321 struct {
	Slot          string                  `json:"slot"`
	ProposerIndex string                  `json:"proposer_index"`
	ParentRoot    string                  `json:"parent_root"`
	StateRoot     string                  `json:"state_root"`
	Body          *BeaconBlockBodyEip8321 `json:"body"`
}

type SignedBeaconBlockEip8321 struct {
	Message   *BeaconBlockEip8321 `json:"message"`
	Signature string              `json:"signature"`
}

var _ SignedMessageJsoner = &SignedBeaconBlockEip8321{}

func (s *SignedBeaconBlockEip8321) MessageRawJson() ([]byte, error) { return json.Marshal(s.Message) }
func (s *SignedBeaconBlockEip8321) SigString() string               { return s.Signature }

func SignedBeaconBlockEip8321FromConsensus(s *ethpb.SignedBeaconBlockEip8321) (*SignedBeaconBlockEip8321, error) {
	if s == nil || s.Block == nil || s.Block.Body == nil {
		return nil, fmt.Errorf("nil EIP-8321 block")
	}
	b := s.Block
	body := b.Body
	registrations := make([]*SignedRandaoCommitmentRegistration, len(body.RandaoCommitmentRegistrations))
	for i, r := range body.RandaoCommitmentRegistrations {
		if r == nil || r.Message == nil {
			return nil, fmt.Errorf("nil RANDAO registration at index %d", i)
		}
		registrations[i] = &SignedRandaoCommitmentRegistration{
			Message:   &RandaoCommitmentRegistration{ValidatorIndex: strconv.FormatUint(uint64(r.Message.ValidatorIndex), 10), Commitment: hexutil.Encode(r.Message.Commitment)},
			Signature: hexutil.Encode(r.Signature),
		}
	}
	attestations := make([]*PayloadAttestation, len(body.PayloadAttestations))
	for i, a := range body.PayloadAttestations {
		attestations[i] = PayloadAttestationFromConsensus(a)
	}
	return &SignedBeaconBlockEip8321{
		Signature: hexutil.Encode(s.Signature),
		Message: &BeaconBlockEip8321{
			Slot: strconv.FormatUint(uint64(b.Slot), 10), ProposerIndex: strconv.FormatUint(uint64(b.ProposerIndex), 10),
			ParentRoot: hexutil.Encode(b.ParentRoot), StateRoot: hexutil.Encode(b.StateRoot),
			Body: &BeaconBlockBodyEip8321{
				BeaconBlockBodyGloas: BeaconBlockBodyGloas{
					Eth1Data: Eth1DataFromConsensus(body.Eth1Data), Deposits: DepositsFromConsensus(body.Deposits),
					RandaoReveal: hexutil.Encode(body.RandaoReveal), Graffiti: hexutil.Encode(body.Graffiti),
					ProposerSlashings: ProposerSlashingsFromConsensus(body.ProposerSlashings),
					AttesterSlashings: AttesterSlashingsGloasFromConsensus(body.AttesterSlashings), Attestations: AttsGloasFromConsensus(body.Attestations),
					VoluntaryExits: SignedExitsFromConsensus(body.VoluntaryExits), SyncAggregate: SyncAggregateFromConsensus(body.SyncAggregate),
					BLSToExecutionChanges:     SignedBLSChangesFromConsensus(body.BlsToExecutionChanges),
					SignedExecutionPayloadBid: SignedExecutionPayloadBidFromConsensus(body.SignedExecutionPayloadBid),
					PayloadAttestations:       attestations, ParentExecutionRequests: ExecutionRequestsGloasFromConsensus(body.ParentExecutionRequests),
				},
				HashChainReveal: hexutil.Encode(body.HashChainReveal), RandaoCommitmentRegistrations: registrations,
			},
		},
	}, nil
}
