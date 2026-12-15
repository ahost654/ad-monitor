package payments

import "testing"

func TestValidateTronAddress(t *testing.T) {
	valid := []string{
		"TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", // Official TRON USDT contract
		"T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
	}
	for _, addr := range valid {
		if !ValidateTronAddress(addr) {
			t.Fatalf("expected valid TRON address: %s", addr)
		}
	}
	invalid := []string{
		"",
		"TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6x", // bad checksum
		"0x7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		"1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa", // Bitcoin P2PKH
		"Tshort",
	}
	for _, addr := range invalid {
		if ValidateTronAddress(addr) {
			t.Fatalf("expected invalid TRON address: %s", addr)
		}
	}
}

func TestParseTronGridEvents(t *testing.T) {
	body := []byte(`{"data":[{"transaction_id":"abc","block_number":100,"block_timestamp":1765790000000,"event_index":0,"result":{"to":"TDest","value":"2500000"}}]}`)
	got, err := ParseTronGridEvents(body, "tron", "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", 120)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].AmountMicro != 2_500_000 || got[0].Confirmations != 21 || got[0].To != "TDest" {
		t.Fatalf("%+v", got)
	}
	if _, err := ParseTronGridEvents([]byte("{"), "tron", "x", 1); err == nil {
		t.Fatal("expected invalid json to fail")
	}
}

func TestParseTronAccountTRC20(t *testing.T) {
	const usdt = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
	body := []byte(`{
		"data": [
			{
				"transaction_id": "tx_valid",
				"block_timestamp": 1765790000000,
				"from": "TSender",
				"to": "TRecipient",
				"type": "Transfer",
				"value": "30000000",
				"token_info": {"address": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", "symbol": "USDT", "decimals": 6}
			},
			{
				"transaction_id": "tx_fake_token",
				"block_timestamp": 1765790001000,
				"from": "TSender",
				"to": "TRecipient",
				"type": "Transfer",
				"value": "30000000",
				"token_info": {"address": "TFakeContract", "symbol": "USDT", "decimals": 6}
			},
			{
				"transaction_id": "tx_approval",
				"block_timestamp": 1765790002000,
				"from": "TSender",
				"to": "TRecipient",
				"type": "Approval",
				"value": "30000000",
				"token_info": {"address": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", "symbol": "USDT", "decimals": 6}
			}
		],
		"meta": {"fingerprint": "next_page_1"}
	}`)
	got, next, err := ParseTronAccountTRC20(body, "tron", usdt)
	if err != nil {
		t.Fatal(err)
	}
	if next != "next_page_1" {
		t.Fatalf("expected fingerprint next_page_1, got %q", next)
	}
	if len(got) != 1 || got[0].TxID != "tx_valid" || got[0].AmountMicro != 30_000_000 || got[0].To != "TRecipient" {
		t.Fatalf("unexpected transfers: %+v", got)
	}
}

func TestParseTronTxInfo(t *testing.T) {
	okBody := []byte(`{"id":"tx1","blockNumber":500,"receipt":{"result":"SUCCESS"}}`)
	r, err := ParseTronTxInfo(okBody)
	if err != nil || !r.Found || !r.Success || r.BlockNumber != 500 {
		t.Fatalf("unexpected receipt: %+v (%v)", r, err)
	}
	revertBody := []byte(`{"id":"tx2","blockNumber":501,"receipt":{"result":"REVERT"}}`)
	r, err = ParseTronTxInfo(revertBody)
	if err != nil || !r.Found || r.Success {
		t.Fatalf("expected failed receipt: %+v (%v)", r, err)
	}
	emptyBody := []byte(`{}`)
	r, err = ParseTronTxInfo(emptyBody)
	if err != nil || r.Found {
		t.Fatalf("expected unconfirmed/missing receipt: %+v (%v)", r, err)
	}
}
