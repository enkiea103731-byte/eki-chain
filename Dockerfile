FROM ethereum/client-go:v1.13.14
WORKDIR /data
COPY genesis.json /data/genesis.json
RUN geth --datadir /data/eki-data init /data/genesis.json
EXPOSE 8545
ENTRYPOINT []
CMD sh -c "geth --datadir /data/eki-data --networkid 70101 --http --http.addr 0.0.0.0 --http.port ${PORT:-8545} --http.api eth,net,web3 --http.corsdomain '*' --http.vhosts '*' --nodiscover --maxpeers 0 --port 0 --ipcdisable --authrpc.addr 127.0.0.1 --authrpc.port 8551"
