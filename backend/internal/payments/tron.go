package payments

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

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
