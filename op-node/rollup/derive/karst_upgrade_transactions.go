package derive

import (
	"bytes"
	_ "embed"
	"fmt"

	"github.com/ethereum-optimism/optimism/op-core/forks"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

//go:embed karst_nut_bundle.json
var karstNUTBundleJSON []byte

// KarstNetworkUpgradeTransactions returns the NUT bundle deposit transactions for the Karst
// fork activation block, along with the total gas required by those transactions.
func KarstNetworkUpgradeTransactions() ([]hexutil.Bytes, uint64, error) {
	bundle, err := ReadNUTBundle(forks.Karst, bytes.NewReader(karstNUTBundleJSON))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to read Karst NUT bundle: %w", err)
	}

	txs, err := bundle.ToDepositTransactions()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to convert Karst NUT bundle to deposit transactions: %w", err)
	}

	var upgradeGas uint64
	for _, nutTx := range bundle.Transactions {
		upgradeGas += nutTx.GasLimit
	}

	return txs, upgradeGas, nil
}
