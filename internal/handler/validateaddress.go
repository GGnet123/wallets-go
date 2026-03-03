package handler

import (
	"net/http"
	"wallets-go/internal/wallet"

	"github.com/ethereum/go-ethereum/common"
)

type validateAddressRequest struct {
	Gate    string `json:"gate"`
	Address string `json:"address"`
}

type validateAddressResponse struct {
	Valid bool `json:"valid"`
}

func ValidateAddress(registry *wallet.Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req validateAddressRequest
		if err := decodeJSON(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if _, ok := registry.Get(req.Gate); !ok {
			respondError(w, http.StatusBadRequest, "unknown gate: "+req.Gate)
			return
		}

		valid := common.IsHexAddress(req.Address)
		respondJSON(w, http.StatusOK, validateAddressResponse{Valid: valid})
	}
}
