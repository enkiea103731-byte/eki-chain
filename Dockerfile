FROM ethereum/client-go:latest
WORKDIR /data
COPY genesis.json /data/genesis.json
RUN geth --datadir /data init /data/genesis.json
CMD sh -c "geth --datadir /data --networkid 70101 --http --http.addr 0.0.0.0 --http.port ${PORT:-10000} --http.api eth,net,web3,txpool --http.corsdomain '*' --http.vhosts '*' --ws --ws.addr 0.0.0.0 --ws.port ${PORT:-10000} --syncmode full --gcmode archive --nodiscover --maxpeers 0 --authrpc.addr 127.0.0.1 --authrpc.port 8551 --authrpc.vhosts '*'"
