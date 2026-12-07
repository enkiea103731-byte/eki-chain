FROM ethereum/client-go:latest
WORKDIR /data
COPY genesis.json /data/genesis.json
COPY proxy.py /proxy.py
RUN geth --datadir /data init /data/genesis.json
CMD sh -c "geth --datadir /data --networkid 70101 --http --http.addr 127.0.0.1 --http.port 8545 --http.api eth,net,web3 --http.corsdomain '*' --http.vhosts '*' --syncmode full --gcmode archive --port 30303 --authrpc.port 8551 --nodiscover --maxpeers 0 & python3 /proxy.py"
