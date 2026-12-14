package rest_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ciphermountain/exchange-client/go/pkg/rest"
)

func TestAccountScopesDecode(t *testing.T) {
	t.Parallel()

	accountJSON := `{"id":"acc-1","public_id":"pub-1","config":{"active_symbols":["BTC"]},"scopes":["service-payments:arbitrate","service-payments:admin"]}`

	var account rest.Account
	require.NoError(t, json.Unmarshal([]byte(accountJSON), &account))

	require.NotNil(t, account.Scopes)
	assert.Equal(t, []string{"service-payments:arbitrate", "service-payments:admin"}, *account.Scopes)
}

func TestAccountScopesAbsentIsNil(t *testing.T) {
	t.Parallel()

	accountJSON := `{"id":"acc-1","public_id":"pub-1","config":{"active_symbols":["BTC"]}}`

	var account rest.Account
	require.NoError(t, json.Unmarshal([]byte(accountJSON), &account))

	assert.Nil(t, account.Scopes)
}

func TestAccountScopesNilOmitted(t *testing.T) {
	t.Parallel()

	account := rest.Account{Id: "acc-1", PublicId: "pub-1", Config: rest.AccountConfig{ActiveSymbols: []string{"BTC"}}}

	data, err := json.Marshal(account)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	assert.NotContains(t, fields, "scopes")
}
