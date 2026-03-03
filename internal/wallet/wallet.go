package wallet

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"wallets-go/internal/config"

	bip32 "github.com/tyler-smith/go-bip32"
	bip39 "github.com/tyler-smith/go-bip39"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type Registry map[string]*Wallet

const hardenedOffset = 0x80000000

func (r Registry) Get(name string) (*Wallet, bool) {
	w, ok := r[name]
	return w, ok
}

type Wallet struct {
	seed []byte
}

func New(cfg *config.Config) (*Registry, error) {
	registry := make(Registry, len(cfg.Gates))
	for _, gate := range cfg.Gates {
		seed := bip39.NewSeed(gate.Mnemonic, "")
		registry[gate.Name] = &Wallet{seed: seed}
	}

	return &registry, nil
}

func (w *Wallet) GetAddress(account, change, index uint32) (string, error) {
	privateKey, err := w.derivePrivateKey(account, change, index)
	if err != nil {
		return "", err
	}
	return crypto.PubkeyToAddress(privateKey.PublicKey).Hex(), nil
}

type TxParams struct {
	To                      string
	ValueWei                string
	Data                    string
	Nonce                   uint64
	ChainID                 int64
	GasLimit                uint64
	MaxFeePerGasWei         string
	MaxPriorityFeePerGasWei string
}

type SignedTx struct {
	TxHash   string
	SignedTx string
}

func (w *Wallet) derivePrivateKey(
	account uint32,
	change uint32,
	index uint32,
) (*ecdsa.PrivateKey, error) {
	masterKey, err := bip32.NewMasterKey(w.seed)
	if err != nil {
		return nil, err
	}

	purpose, err := masterKey.NewChildKey(44 + hardenedOffset)
	if err != nil {
		return nil, err
	}

	coinType, err := purpose.NewChildKey(60 + hardenedOffset)
	if err != nil {
		return nil, err
	}

	accountKey, err := coinType.NewChildKey(account + hardenedOffset)
	if err != nil {
		return nil, err
	}

	changeKey, err := accountKey.NewChildKey(change)
	if err != nil {
		return nil, err
	}

	addressKey, err := changeKey.NewChildKey(index)
	if err != nil {
		return nil, err
	}

	privateKey, err := crypto.ToECDSA(addressKey.Key)
	if err != nil {
		return nil, err
	}

	return privateKey, nil
}

func (w *Wallet) SignTx(account, change, addressIndex uint32, params TxParams) (*SignedTx, error) {
	privateKey, err := w.derivePrivateKey(account, change, addressIndex)
	if err != nil {
		return nil, fmt.Errorf("to ECDSA: %w", err)
	}

	chainID := big.NewInt(params.ChainID)
	toAddr := common.HexToAddress(params.To)

	value, ok := new(big.Int).SetString(params.ValueWei, 10)
	if !ok {
		return nil, fmt.Errorf("invalid value_wei: %q", params.ValueWei)
	}
	maxFee, ok := new(big.Int).SetString(params.MaxFeePerGasWei, 10)
	if !ok {
		return nil, fmt.Errorf("invalid max_fee_per_gas_wei: %q", params.MaxFeePerGasWei)
	}
	maxPriorityFee, ok := new(big.Int).SetString(params.MaxPriorityFeePerGasWei, 10)
	if !ok {
		return nil, fmt.Errorf("invalid max_priority_fee_per_gas_wei: %q", params.MaxPriorityFeePerGasWei)
	}

	var dataBytes []byte
	if params.Data != "" && params.Data != "0x" {
		dataBytes, err = hex.DecodeString(strings.TrimPrefix(params.Data, "0x"))
		if err != nil {
			return nil, fmt.Errorf("invalid data hex: %w", err)
		}
	}

	tx := types.NewTx(&types.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     params.Nonce,
		GasTipCap: maxPriorityFee,
		GasFeeCap: maxFee,
		Gas:       params.GasLimit,
		To:        &toAddr,
		Value:     value,
		Data:      dataBytes,
	})

	signer := types.NewLondonSigner(chainID)
	signedTx, err := types.SignTx(tx, signer, privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign transaction: %w", err)
	}

	rawBytes, err := signedTx.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("marshal transaction: %w", err)
	}

	return &SignedTx{
		TxHash:   signedTx.Hash().Hex(),
		SignedTx: "0x" + hex.EncodeToString(rawBytes),
	}, nil
}
