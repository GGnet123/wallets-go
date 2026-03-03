package handler

import (
	"net/http"

	"wallets-go/internal/wallet"
)

type txRequest struct {
	Gate         string       `json:"gate"`
	Account      uint32       `json:"account"`
	Change       uint32       `json:"change"`
	AddressIndex uint32       `json:"address_index"`
	TxParams     txParamsJSON `json:"tx_params"`
}

type txParamsJSON struct {
	To                      string `json:"to"`
	ValueWei                string `json:"value_wei"`
	Data                    string `json:"data"`
	Nonce                   uint64 `json:"nonce"`
	ChainID                 int64  `json:"chain_id"`
	GasLimit                uint64 `json:"gas_limit"`
	MaxFeePerGasWei         string `json:"max_fee_per_gas_wei"`
	MaxPriorityFeePerGasWei string `json:"max_priority_fee_per_gas_wei"`
}

type txResponse struct {
	TxHash   string `json:"tx_hash"`
	SignedTx string `json:"signed_tx"`
}

func SignTx(registry *wallet.Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req txRequest
		if err := decodeJSON(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		wlt, ok := registry.Get(req.Gate)
		if !ok {
			respondError(w, http.StatusBadRequest, "unknown gate: "+req.Gate)
			return
		}

		result, err := wlt.SignTx(req.Account, req.Change, req.AddressIndex, wallet.TxParams{
			To:                      req.TxParams.To,
			ValueWei:                req.TxParams.ValueWei,
			Data:                    req.TxParams.Data,
			Nonce:                   req.TxParams.Nonce,
			ChainID:                 req.TxParams.ChainID,
			GasLimit:                req.TxParams.GasLimit,
			MaxFeePerGasWei:         req.TxParams.MaxFeePerGasWei,
			MaxPriorityFeePerGasWei: req.TxParams.MaxPriorityFeePerGasWei,
		})
		if err != nil {
			respondError(w, http.StatusUnprocessableEntity, "sign tx failed: "+err.Error())
			return
		}

		respondJSON(w, http.StatusOK, txResponse{
			TxHash:   result.TxHash,
			SignedTx: result.SignedTx,
		})
	}
}
