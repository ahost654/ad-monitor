package payments

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// ValidateTronAddress verifies a Base58Check TRON address (version byte 0x41 + 20-byte hash + 4-byte checksum).
func ValidateTronAddress(addr string) bool {
	if len(addr) != 34 || !strings.HasPrefix(addr, "T") {
		return false
	}
	decoded, ok := decodeBase58(addr)
	if !ok || len(decoded) != 25 || decoded[0] != 0x41 {
		return false
	}
	first := sha256.Sum256(decoded[:21])
	second := sha256.Sum256(first[:])
	return decoded[21] == second[0] &&
		decoded[22] == second[1] &&
		decoded[23] == second[2] &&
		decoded[24] == second[3]
}

func decodeBase58(input string) ([]byte, bool) {
	if input == "" {
		return nil, false
	}
	var zeros int
	for i := 0; i < len(input) && input[i] == '1'; i++ {
		zeros++
	}
	size := len(input)*733/1000 + 1
	buf := make([]byte, size)
	for i := 0; i < len(input); i++ {
		idx := strings.IndexByte(base58Alphabet, input[i])
		if idx < 0 {
			return nil, false
		}
		carry := idx
		for j := size - 1; j >= 0; j-- {
			carry += 58 * int(buf[j])
			buf[j] = byte(carry % 256)
			carry /= 256
		}
	}
	start := 0
	for start < size && buf[start] == 0 {
		start++
	}
	out := make([]byte, zeros+(size-start))
	copy(out[zeros:], buf[start:])
	return out, true
}

type tronEnvelope struct {
	Data []tronEvent `json:"data"`
}

type tronEvent struct {
	TransactionID  string         `json:"transaction_id"`
	BlockNumber    int64          `json:"block_number"`
	BlockTimestamp int64          `json:"block_timestamp"`
	EventIndex     int            `json:"event_index"`
	Result         map[string]any `json:"result"`
}

// ParseTronGridEvents converts a TronGrid contract-events payload into transfers.
// Only the configured official contract is accepted by the caller.
func ParseTronGridEvents(body []byte, network, contract string, latestBlock int64) ([]Transfer, error) {
	var envelope tronEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("tron response")
	}
	out := make([]Transfer, 0, len(envelope.Data))
	for _, event := range envelope.Data {
		to, _ := event.Result["to"].(string)
		if to == "" {
			to, _ = event.Result["1"].(string)
		}
		valueRaw, _ := event.Result["value"].(string)
		if valueRaw == "" {
			if n, ok := event.Result["value"].(float64); ok {
				valueRaw = strconv.FormatInt(int64(n), 10)
			}
		}
		amount, err := strconv.ParseInt(valueRaw, 10, 64)
		if err != nil || event.TransactionID == "" || to == "" {
			continue
		}
		conf := 0
		if latestBlock > 0 && event.BlockNumber > 0 && latestBlock >= event.BlockNumber {
			conf = int(latestBlock - event.BlockNumber + 1)
		}
		out = append(out, Transfer{
			Network:       network,
			TxID:          event.TransactionID,
			EventIndex:    event.EventIndex,
			Contract:      contract,
			To:            to,
			AmountMicro:   amount,
			Success:       true,
			Confirmations: conf,
			BlockNumber:   event.BlockNumber,
			BlockTime:     time.UnixMilli(event.BlockTimestamp).UTC(),
		})
	}
	return out, nil
}

type tronAccountTRC20Envelope struct {
	Data []tronAccountTRC20Item `json:"data"`
	Meta struct {
		Fingerprint string `json:"fingerprint"`
	} `json:"meta"`
}

type tronAccountTRC20Item struct {
	TransactionID  string `json:"transaction_id"`
	BlockTimestamp int64  `json:"block_timestamp"`
	From           string `json:"from"`
	To             string `json:"to"`
	Type           string `json:"type"`
	Value          string `json:"value"`
	TokenInfo      struct {
		Address  string `json:"address"`
		Symbol   string `json:"symbol"`
		Decimals int    `json:"decimals"`
	} `json:"token_info"`
}

// ParseTronAccountTRC20 parses TronGrid /v1/accounts/{address}/transactions/trc20 payloads.
// Only Transfer events for the exact configured official contract with 6 decimals are returned.
func ParseTronAccountTRC20(body []byte, network, officialContract string) ([]Transfer, string, error) {
	var envelope tronAccountTRC20Envelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, "", fmt.Errorf("tron trc20 response")
	}
	out := make([]Transfer, 0, len(envelope.Data))
	for _, item := range envelope.Data {
		if !strings.EqualFold(item.Type, "Transfer") {
			continue
		}
		if item.TokenInfo.Address != officialContract || item.TokenInfo.Decimals != 6 {
			continue
		}
		amount, err := strconv.ParseInt(item.Value, 10, 64)
		if err != nil || amount <= 0 || item.TransactionID == "" || item.To == "" {
			continue
		}
		out = append(out, Transfer{
			Network:     network,
			TxID:        item.TransactionID,
			EventIndex:  0,
			Contract:    item.TokenInfo.Address,
			To:          item.To,
			AmountMicro: amount,
			Success:     true,
			BlockTime:   time.UnixMilli(item.BlockTimestamp).UTC(),
		})
	}
	return out, envelope.Meta.Fingerprint, nil
}

// TronTxReceipt is the confirmation and execution status from /wallet/gettransactioninfobyid.
type TronTxReceipt struct {
	BlockNumber int64
	Success     bool
	Found       bool
}

// ParseTronTxInfo extracts block inclusion and smart-contract execution result.
func ParseTronTxInfo(body []byte) (TronTxReceipt, error) {
	var payload struct {
		ID          string `json:"id"`
		BlockNumber int64  `json:"blockNumber"`
		Receipt     struct {
			Result string `json:"result"`
		} `json:"receipt"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return TronTxReceipt{}, fmt.Errorf("tron tx info")
	}
	if payload.ID == "" || payload.BlockNumber <= 0 {
		return TronTxReceipt{Found: false}, nil
	}
	// Empty receipt.result means basic transfer succeeded; for TRC20 contract calls, SUCCESS is required.
	ok := payload.Receipt.Result == "" || strings.EqualFold(payload.Receipt.Result, "SUCCESS")
	return TronTxReceipt{
		BlockNumber: payload.BlockNumber,
		Success:     ok,
		Found:       true,
	}, nil
}
