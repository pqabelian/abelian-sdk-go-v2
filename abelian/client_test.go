package abelian

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientDo_SuccessAndBasicAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "rpcuser" || pass != "rpcpass" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("Unauthorized"))
			return
		}
		var req JSONRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if req.Method != "getinfo" {
			t.Fatalf("expected method getinfo, got %s", req.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":{"blocks":584806,"testnet":false,"version":20000,"protocolversion":70002,"relayfee":0.0001,"netid":0},"error":null,"id":"1"}`))
	}))
	defer srv.Close()

	cfg := NewClientConfig(srv.URL, WithAuth("rpcuser", "rpcpass"), WithTimeout(5))
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	info, err := client.GetChainInfo()
	if err != nil {
		t.Fatalf("GetChainInfo: %v", err)
	}
	if info.NumBlocks != 584806 {
		t.Fatalf("expected 584806 blocks, got %d", info.NumBlocks)
	}
}

func TestClientDo_Non2xxHTTPStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("401 Unauthorized"))
	}))
	defer srv.Close()

	client, err := NewClient(NewClientConfig(srv.URL, WithTimeout(5)))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.GetChainInfo()
	if err == nil {
		t.Fatal("expected error for HTTP 401, got nil")
	}
	if !strings.Contains(err.Error(), "HTTP status 401") {
		t.Fatalf("expected HTTP status 401 error, got: %v", err)
	}
}

func TestTxConfirmationsJSONTag(t *testing.T) {
	tx := Tx{TxID: "abc", Confirmations: 12}
	raw, err := json.Marshal(tx)
	if err != nil {
		t.Fatalf("marshal tx: %v", err)
	}
	if !strings.Contains(string(raw), `"confirmations":12`) {
		t.Fatalf("expected lowercase json tag confirmations, got: %s", string(raw))
	}
}
