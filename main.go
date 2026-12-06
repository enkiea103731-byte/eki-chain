package main
import ("encoding/json";"fmt";"io";"net/http";"os";"sync";"time")
type Block struct { Index int `json:"index"`; Timestamp string `json:"timestamp"`; Data string `json:"data"`; PrevHash string `json:"prevHash"`; Hash string `json:"hash"` }
var blocks []Block
var mu sync.Mutex
func main(){
 blocks = append(blocks, Block{Index:0, Timestamp:time.Now().String(), Data:"EKI Chain Genesis Block", PrevHash:"0", Hash:"1b20ac1f"})
 go func(){ for { time.Sleep(60*time.Second); mu.Lock(); last:=blocks[len(blocks)-1]; blocks=append(blocks, Block{Index:last.Index+1, Timestamp:time.Now().String(), Data:"SYNC SOLANA $EKI Supply: 999965428.449344", PrevHash:last.Hash, Hash:fmt.Sprintf("%x", time.Now().UnixNano())}); mu.Unlock() } }()
 handleRPC := func(w http.ResponseWriter, r *http.Request){
  w.Header().Set("Access-Control-Allow-Origin","*")
  w.Header().Set("Access-Control-Allow-Headers","Content-Type")
  w.Header().Set("Content-Type","application/json")
  if r.Method=="OPTIONS" { w.WriteHeader(200); return }
  if r.Method=="POST" {
   body,_:=io.ReadAll(r.Body)
   var batch []map[string]interface{}
   var single map[string]interface{}
   isBatch:=false
   if len(body)>0 && body[0]=='[' { json.Unmarshal(body,&batch); isBatch=true } else { json.Unmarshal(body,&single); batch=[]map[string]interface{}{single} }
   var out []map[string]interface{}
   for _, req := range batch {
    method,_:=req["method"].(string); id:=req["id"]; if id==nil { id=1 }
    mu.Lock(); count:=len(blocks); mu.Unlock()
    var result interface{}
    switch method {
    case "eth_chainId": result="0x111d5"
    case "net_version": result="70101"
    case "eth_blockNumber": result=fmt.Sprintf("0x%x",count)
    case "eth_getBalance": result="0x0"
    case "eth_gasPrice": result="0x0"
    case "eth_accounts": result=[]string{}
    case "eth_getBlockByNumber":
     result=map[string]interface{}{"number":fmt.Sprintf("0x%x",count),"hash":"0x1b20ac1f","parentHash":"0x0","timestamp":fmt.Sprintf("0x%x",time.Now().Unix()),"transactions":[]string{},"miner":"0x0000000000000000000000000000000000000000"}
    case "web3_clientVersion": result="EKI-Chain/1.0"
    default: result=fmt.Sprintf("0x%x",count)
    }
    out=append(out, map[string]interface{}{"jsonrpc":"2.0","id":id,"result":result})
   }
   if isBatch { json.NewEncoder(w).Encode(out) } else { json.NewEncoder(w).Encode(out[0]) }
   return
  }
  mu.Lock(); defer mu.Unlock()
  json.NewEncoder(w).Encode(map[string]interface{}{"id":1,"jsonrpc":"2.0","result":blocks})
 }
 http.HandleFunc("/rpc", handleRPC)
 http.HandleFunc("/", handleRPC)
 http.HandleFunc("/wallet", func(w http.ResponseWriter, r *http.Request){ w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"endereco_local":"EKI_04e7233e","solana_wallet":"A54t","token":"DEw63","supply":"999965428.449344"}) })
 port:=os.Getenv("PORT"); if port=="" { port="8080" }
 fmt.Println("API em http://localhost:"+port)
 http.ListenAndServe(":"+port,nil)
}
