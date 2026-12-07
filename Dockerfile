FROM ethereum/client-go:latest
WORKDIR /data
COPY genesis.json /data/genesis.json
COPY keystore /data/keystore
COPY password.txt /data/password.txt
RUN geth --datadir /data init /data/genesis.json || true
COPY proxy.py /proxy.py
CMD sh -c "geth --datadir /data --networkid 70101 --http --http.addr 127.0.0.1 --http.port 8545 --http.api eth,net,web3 --http.corsdomain '*' --http.vhosts '*' --syncmode full --gcmode archive --mine --miner.etherbase 0x0000000000000000000000000000000000000000 --unlock 0x0000000000000000000000000000000000000000 --password /data/password.txt --allow-insecure-unlock --port 30303 --authrpc.port 8551 --nodiscover --maxpeers 0 & python3 /proxy.py"
