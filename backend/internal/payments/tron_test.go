package payments

import "testing"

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
