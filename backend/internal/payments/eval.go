package payments

import "time"

// Transfer is a normalized token movement from any blockchain provider.
type Transfer struct {
	Network       string
	TxID          string
	EventIndex    int
	Contract      string
	To            string
	AmountMicro   int64
	Success       bool
	Confirmations int
	BlockNumber   int64
	BlockTime     time.Time
	Removed       bool
}

// Invoice is the snapshot used to judge a transfer.
type Invoice struct {
	Network        string
	Contract       string
	Address        string
	AmountMicro    int64
	ReceivedMicro  int64
	ExpiresAt      time.Time
	RequiredConf   int
}

// Result is the pure decision for one transfer. Duplicate suppression is a
// database constraint and is intentionally outside this function.
type Result struct {
	Credit bool
	Status string
	Reason string
	Activate bool
}

// Evaluate applies the payment rules to one transfer and the current invoice.
func Evaluate(invoice Invoice, transfer Transfer, now time.Time) Result {
	if transfer.Removed {
		return Result{Reason: "reorg"}
	}
	if !transfer.Success {
		return Result{Reason: "failed"}
	}
	if transfer.Network != invoice.Network {
		return Result{Reason: "network"}
	}
	if !equalContract(transfer.Contract, invoice.Contract) {
		return Result{Reason: "token"}
	}
	if transfer.To != invoice.Address {
		return Result{Reason: "recipient"}
	}
	if transfer.AmountMicro <= 0 {
		return Result{Reason: "amount"}
	}
	onTime := !transfer.BlockTime.After(invoice.ExpiresAt)
	next := invoice.ReceivedMicro + transfer.AmountMicro
	if !onTime {
		return Result{Credit: true, Status: "manual_review", Reason: "late"}
	}
	if transfer.Confirmations < invoice.RequiredConf {
		status := "detected"
		if transfer.Confirmations > 0 {
			status = "confirming"
		}
		return Result{Credit: true, Status: status, Reason: "confirming"}
	}
	switch {
	case next < invoice.AmountMicro:
		return Result{Credit: true, Status: "underpaid", Reason: "underpaid"}
	case next == invoice.AmountMicro:
		return Result{Credit: true, Status: "confirmed", Reason: "confirmed", Activate: true}
	default:
		return Result{Credit: true, Status: "overpaid", Reason: "overpaid", Activate: true}
	}
}

func equalContract(a, b string) bool {
	return a == b
}

// ExpireStatus decides what happens to an unpaid invoice after its deadline.
func ExpireStatus(status string, received, amount int64, expiresAt, now time.Time) (string, bool) {
	if now.Before(expiresAt) {
		return status, false
	}
	switch status {
	case "pending", "detected", "confirming", "underpaid":
		if received > 0 && received < amount {
			return "manual_review", true
		}
		if received == 0 {
			return "expired", true
		}
	}
	return status, false
}
