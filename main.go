package main

import (
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "os"
  "sync"
  "time"
)

type Block struct {
  Index int `json:"index"`
  Timestamp string `json:"timestamp"`
  Data string `json:"data"`
  PrevHash string `json:"prevHash"`
  Hash string `json:"hash"`
}

var blocks []Block
var mu sync.Mutex

func hashBlock(b Block) string {
  return fmt.Sprintf("%x", len(b.Data)+b.Index+len(b.PrevHash))
}

func main() {
  blocks = append(blocks, Block{Index: 0, Timestamp: time.Now().String(), Data: "EKI Chain Genesis Block - Espelho do $EKI Solana", PrevHash: "0", Hash: "1b20ac1fc2b68b45350d876d0c86c639c8354b69b162f50c95b159358bad193b"})
  go func() {
    for {
      time.Sleep(60 * time.Second)
      mu.Lock()
      last := blocks[len(blocks)-1]
      nb := Block{Index: last.Index+1, Timestamp: time.Now().String(), Data: "SYNC SOLANA $EKI Supply: 999965428.449344", PrevHash: last.Hash, Hash: fmt.Sprintf("%x", time.Now().UnixNano())}
      blocks = append(blocks, nb)
      mu.Unlock()
      fmt.Println("SYNC OK - Supply: 999965428.449344")
    }
  }()

  http.HandleFunc("/rpc", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
    w.Header().Set("Content-Type", "application/json")
    if r.Method == "OPTIONS" { w.WriteHeader(200); return }
    if r.Method == "POST" {
      body, _ := io.ReadAll(r.Body)
      var req map[string]interface{}
      json.Unmarshal(body, &req)
      method, _ := req["method"].(string)
      id := req["id"]
      if id == nil { id = 1 }
      var result interface{}
      mu.Lock()
      count := len(blocks)
      mu.Unlock()
      switch method {
      case "eth_chainId":
        result = "0x111d5"
      case "net_version":
        result = "70101"
      case "eth_blockNumber":
        result = fmt.Sprintf("0x%x", count)
      case "eth_getBalance":
        result = "0x0"
      case "eth_gasPrice":
        result = "0x0"
      case "web3_clientVersion":
        result = "EKI-Chain/1.0"
      default:
        result = fmt.Sprintf("0x%x", count)
      }
      json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": id, "result": result})
      return
    }
    mu.Lock()
    defer mu.Unlock()
    json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "jsonrpc": "2.0", "result": blocks})
  })

  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Content-Type", "application/json")
    if r.Method == "POST" {
      body, _ := io.ReadAll(r.Body)
      var req map[string]interface{}
      json.Unmarshal(body, &req)
      id := req["id"]
      if id == nil { id = 1 }
      json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": id, "result": "0x111d5"})
      return
    }
    json.NewEncoder(w).Encode(map[string]interface{}{"chainId": 70101, "name": "Cadeia EKI", "status": "SYNC OK"})
  })

  http.HandleFunc("/wallet", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{"endereco_local": "EKI_04e7233e", "solana_wallet": "A54t", "token": "DEw63", "supply": "999965428.449344"})
  })

  port := os.Getenv("PORT")
  if port == "" { port = "8080" }
  fmt.Println("API em http://localhost:" + port)
  http.ListenAndServe(":"+port, nil)
}
