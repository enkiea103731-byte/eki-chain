FROM ethereum/client-go:latest
WORKDIR /data
COPY genesis.json /data/genesis.json
RUN geth --datadir /data init /data/genesis.json
CMD ["geth","--datadir","/data","--networkid","70101","--http","--http.addr","0.0.0.0","--http.port","10000","--http.api","eth,net,web3","--http.corsdomain","*","--http.vhosts","*","--syncmode","full","--gcmode","archive","--port","30303","--authrpc.port","8551","--nodiscover","--maxpeers","0"]
