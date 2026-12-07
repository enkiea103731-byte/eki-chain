FROM ethereum/client-go:latest
WORKDIR /data
COPY proxy.py /proxy.py
RUN echo "eki" > /tmp/password.txt
CMD sh -c "geth --datadir /data --networkid 70101 --http --http.addr 127.0.0.1 --http.port 8545 --http.api eth,net,web3 --http.corsdomain '*' --http.vhosts '*' --syncmode full --gcmode archive --mine --miner.etherbase 0x87b25ca9da8Ee3520dD0760dA7Fd67226db5b01F --unlock 0x87b25ca9da8Ee3520dD0760dA7Fd67226db5b01F --password /tmp/password.txt --allow-insecure-unlock --port 30303 --authrpc.port 8551 --nodiscover --maxpeers 0 & python3 /proxy.py"
