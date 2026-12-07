FROM ethereum/client-go:v1.13.14
WORKDIR /data
COPY genesis.json /data/genesis.json
RUN geth --datadir /data/eki-data init /data/genesis.json
EXPOSE 8545 8546 30303 30303/udp
ENTRYPOINT []
CMD sh -c "geth --datadir /data/eki-data --networkid 70101 --http --http.addr 0.0.0.0 --http.port ${PORT:-8545} --http.api eth,net,web3 --http.corsdomain '*' --http.vhosts '*' --nodiscover --maxpeers 0"
