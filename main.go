package main

import (
  "crypto/ecdsa"
  "crypto/elliptic"
  "crypto/rand"
  "crypto/sha256"
  "encoding/hex"
  "encoding/json"
  "fmt"
  "io"
  "log"
  "net/http"
  "os"
  "strings"
  "time"
)

type Block struct {
  Index int `json:"index"`
  Timestamp string `json:"timestamp"`
  Data string `json:"data"`
  PrevHash string `json:"prevHash"`
  Hash string `json:"hash"`
}

var chain []Block

func calcHash(b Block) string {
  h := sha256.Sum256([]byte(fmt.Sprintf("%d%s%s%s", b.Index, b.Timestamp, b.Data, b.PrevHash)))
  return hex.EncodeToString(h[:])
}

func syncSolana() {
  for {
    body := `{"jsonrpc":"2.0","id":1,"method":"getTokenSupply","params":["DEw63us8KbfoDafiv7ZKzV2o1Q9qnv2sRonyC89ypump"]}`
    req, _ := http.NewRequest("POST", "https://api.mainnet-beta.solana.com", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    resp, err := http.DefaultClient.Do(req)
    if err == nil {
      data, _ := io.ReadAll(resp.Body)
      resp.Body.Close()
      var out map[string]any
      json.Unmarshal(data, &out)
      if r, ok := out["result"].(map[string]any); ok {
        if v, ok := r["value"].(map[string]any); ok {
          supply := v["uiAmountString"]
          b := Block{Index: len(chain), Timestamp: time.Now().String(), Data: fmt.Sprintf("SYNC SOLANA $EKI Supply: %v", supply), PrevHash: chain[len(chain)-1].Hash}
          b.Hash = calcHash(b)
          chain = append(chain, b)
          fmt.Println("SYNC OK - Supply:", supply)
        }
      }
    }
    time.Sleep(60 * time.Second)
  }
}

func main() {
  b := Block{Index: 0, Timestamp: time.Now().String(), Data: "EKI Chain Genesis Block - Espelho do $EKI Solana", PrevHash: "0"}
  b.Hash = calcHash(b)
  chain = append(chain, b)

  priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
  privHex := hex.EncodeToString(priv.D.Bytes())
  pubBytes := elliptic.Marshal(elliptic.P256(), priv.PublicKey.X, priv.PublicKey.Y)
  addr := "EKI_" + hex.EncodeToString(pubBytes)[:20]

  os.WriteFile("private.key", []byte(privHex), 0600)
  os.WriteFile("wallet.json", []byte(fmt.Sprintf(`{"endereco":"%s","rede":"EKI Chain","solana_token":"DEw63us8KbfoDafiv7ZKzV2o1Q9qnv2sRonyC89ypump","solana_wallet":"A54tn5JBBMv7o85p3nXHf349fn5NbkAr6yJqbHwAXHsa"}`, addr)), 0644)

  fmt.Println("EKI Chain - Genesis + Solana Sync")
  fmt.Println("Carteira local: " + addr)
  fmt.Println("Token Solana: DEw63us8KbfoDafiv7ZKzV2o1Q9qnv2sRonyC89ypump")
  fmt.Println("API em http://localhost:8080")

  go syncSolana()

  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(chain)
  })

  http.HandleFunc("/rpc", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]any{"jsonrpc":"2.0","id":1,"result": chain})
  })

  http.HandleFunc("/wallet", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"endereco_local": addr, "solana_wallet": "A54tn5JBBMv7o85p3nXHf349fn5NbkAr6yJqbHwAXHsa", "token": "DEw63us8KbfoDafiv7ZKzV2o1Q9qnv2sRonyC89ypump"})
  })

  log.Fatal(http.ListenAndServe(":8080", nil))
}
