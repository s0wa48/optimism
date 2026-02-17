package derive

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/ethereum-optimism/optimism/op-core/forks"
	"github.com/stretchr/testify/require"
)

func TestKarstUpgradeTransactions(t *testing.T) {
	txs, upgradeGas, err := UpgradeTransactionsFromNUTBundle(forks.Karst, karstNUTBundleJSON)
	require.NoError(t, err)

	// The placeholder bundle is empty, so no txs and zero gas.
	// Update this test when the bundle is populated.
	require.Empty(t, txs)
	require.Equal(t, uint64(0), upgradeGas)
}

func TestKarstUpgradeTransactionsGasAccounting(t *testing.T) {
	txs, upgradeGas, err := UpgradeTransactionsFromNUTBundle(forks.Karst, karstNUTBundleJSON)
	require.NoError(t, err)

	// Verify that upgradeGas equals the sum of per-tx gas limits.
	var expectedGas uint64
	for _, tx := range txs {
		_, dep := toDepositTxn(t, tx)
		expectedGas += dep.Gas()
	}
	require.Equal(t, expectedGas, upgradeGas)
}

func TestKarstUpgradeTransactionsDepositProperties(t *testing.T) {
	txs, _, err := UpgradeTransactionsFromNUTBundle(forks.Karst, karstNUTBundleJSON)
	require.NoError(t, err)

	for i, tx := range txs {
		_, dep := toDepositTxn(t, tx)
		require.Equal(t, big.NewInt(0), dep.Mint(), "tx %d: mint must be zero", i)
		require.Equal(t, big.NewInt(0), dep.Value(), "tx %d: value must be zero", i)
		require.False(t, dep.IsSystemTx(), "tx %d: must not be a system tx", i)
	}
}

func TestKarstNUTBundleEmbedValid(t *testing.T) {
	require.NotEmpty(t, karstNUTBundleJSON, "embedded bundle must not be empty")

	bundle, err := ReadNUTBundle("karst", bytes.NewReader(karstNUTBundleJSON))
	require.NoError(t, err)
	require.Equal(t, "1.0.0", bundle.Metadata.Version)
}
