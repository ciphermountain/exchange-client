package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaymentOrderChainStatusValid(t *testing.T) {
	assert.True(t, PaymentChainFailed.Valid())
	assert.True(t, PaymentChainOpen.Valid())
	assert.True(t, PaymentChainFilled.Valid())
	assert.True(t, PaymentChainCancelled.Valid())
	assert.False(t, PaymentOrderChainStatus("BOGUS").Valid())
}

func TestPaymentOrderChainLegRejectionReasonValid(t *testing.T) {
	assert.True(t, LegRejectionExecutionWindowExpired.Valid())
	assert.True(t, LegRejectionSlippageExceeded.Valid())
	assert.True(t, LegRejectionOrderFailed.Valid())
	assert.True(t, LegRejectionInternal.Valid())
	assert.False(t, PaymentOrderChainLegRejectionReason("raw text").Valid())
}

func TestPaymentOrderChainFailedUnmarshal(t *testing.T) {
	payload := `{"guid":"g","status":"FAILED","orders":[{"index":1,"order_id":"o","status":"CHAIN_LEG_REJECTED","rejection_reason":"slippage_exceeded","executed_avg_price":"","executed_quantity":"","executed_notional":"","slippage_bps_from_reference":"","completed_at":""}]}`

	var chain PaymentOrderChain
	require.NoError(t, json.Unmarshal([]byte(payload), &chain))

	assert.Equal(t, PaymentChainFailed, chain.Status)
	require.Len(t, chain.Orders, 1)
	require.NotNil(t, chain.Orders[0].RejectionReason)
	assert.Equal(t, LegRejectionSlippageExceeded, *chain.Orders[0].RejectionReason)
}
