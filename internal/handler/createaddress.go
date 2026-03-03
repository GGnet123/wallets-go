package handler

import (
	"net/http"
	"wallets-go/internal/wallet"
)

type createAddressRequest struct {
	Gate         string `json:"gate"`
	Account      uint32 `json:"account"`
	Change       uint32 `json:"change"`
	AddressIndex uint32 `json:"address_index"`
}

type createAddressResponse struct {
	Address string `json:"address"`
}

func CreateAddress(registry *wallet.Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createAddressRequest
		if err := decodeJSON(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		wlt, ok := registry.Get(req.Gate)
		if !ok {
			respondError(w, http.StatusBadRequest, "unknown gate: "+req.Gate)
			return
		}

		address, err := wlt.GetAddress(req.Account, req.Change, req.AddressIndex)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}

		respondJSON(w, http.StatusOK, createAddressResponse{Address: address})
	}
}
