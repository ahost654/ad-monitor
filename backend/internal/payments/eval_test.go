package payments

import (
	"testing"
	"time"
)

func invoice() Invoice {
	return Invoice{
		Network:      "tron",
		Contract:     "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		Address:      "TDestinationAddress0000000000000000",
		AmountMicro:  10_000_000,
		RequiredConf: 19,
		ExpiresAt:    time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC),
	}
}

func baseTransfer() Transfer {
	return Transfer{
		Network:       "tron",
		TxID:          "tx1",
		Contract:      "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		To:            "TDestinationAddress0000000000000000",
		AmountMicro:   10_000_000,
		Success:       true,
		Confirmations: 19,
		BlockTime:     time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC),
	}
}

func TestEvaluateExactPayment(t *testing.T) {
	got := Evaluate(invoice(), baseTransfer(), time.Now())
	if !got.Activate || got.Status != "confirmed" {
		t.Fatalf("%+v", got)
	}
}

func TestEvaluateRejectsFakeTokenAndWrongRecipient(t *testing.T) {
	fake := baseTransfer()
	fake.Contract = "TFakeToken"
	if got := Evaluate(invoice(), fake, time.Now()); got.Credit || got.Reason != "token" {
		t.Fatalf("%+v", got)
	}
	wrong := baseTransfer()
	wrong.To = "TSomeoneElse000000000000000000000"
	if got := Evaluate(invoice(), wrong, time.Now()); got.Credit || got.Reason != "recipient" {
		t.Fatalf("%+v", got)
	}
}

func TestEvaluatePartialThenOverpay(t *testing.T) {
	inv := invoice()
	partial := baseTransfer()
	partial.AmountMicro = 4_000_000
	got := Evaluate(inv, partial, time.Now())
	if got.Status != "underpaid" || got.Activate {
		t.Fatalf("%+v", got)
	}
	inv.ReceivedMicro = 4_000_000
	rest := baseTransfer()
	rest.TxID = "tx2"
	rest.AmountMicro = 7_000_000
	got = Evaluate(inv, rest, time.Now())
	if got.Status != "overpaid" || !got.Activate {
		t.Fatalf("%+v", got)
	}
}

func TestEvaluateLateAndReorg(t *testing.T) {
	late := baseTransfer()
	late.BlockTime = invoice().ExpiresAt.Add(time.Minute)
	got := Evaluate(invoice(), late, time.Now())
	if got.Status != "manual_review" || got.Activate || !got.Credit {
		t.Fatalf("%+v", got)
	}
	reorg := baseTransfer()
	reorg.Removed = true
	got = Evaluate(invoice(), reorg, time.Now())
	if got.Credit || got.Reason != "reorg" {
		t.Fatalf("%+v", got)
	}
}

func TestEvaluateConfirmations(t *testing.T) {
	seen := baseTransfer()
	seen.Confirmations = 0
	if got := Evaluate(invoice(), seen, time.Now()); got.Status != "detected" || got.Activate {
		t.Fatalf("%+v", got)
	}
	seen.Confirmations = 3
	if got := Evaluate(invoice(), seen, time.Now()); got.Status != "confirming" {
		t.Fatalf("%+v", got)
	}
}

func TestExpireStatus(t *testing.T) {
	exp := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	status, changed := ExpireStatus("pending", 0, 10, exp, exp.Add(time.Second))
	if status != "expired" || !changed {
		t.Fatalf("%s %v", status, changed)
	}
	status, changed = ExpireStatus("underpaid", 5, 10, exp, exp.Add(time.Second))
	if status != "manual_review" || !changed {
		t.Fatalf("%s %v", status, changed)
	}
	status, _ = ExpireStatus("confirmed", 10, 10, exp, exp.Add(time.Hour))
	if status != "confirmed" {
		t.Fatal(status)
	}
}
