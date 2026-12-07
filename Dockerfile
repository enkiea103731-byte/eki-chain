FROM ethereum/client-go:latest
WORKDIR /data
COPY genesis.json /data/genesis.json
COPY proxy.py /proxy.py
COPY start.sh /start.sh
RUN chmod +x /start.sh && geth --datadir /data init /data/genesis.json
CMD ["/start.sh"]
