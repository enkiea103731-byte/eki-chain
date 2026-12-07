FROM ethereum/client-go:latest
WORKDIR /data
COPY genesis.json /data/genesis.json
COPY proxy.py /proxy.py
RUN geth --datadir /data init /data/genesis.json
CMD ["python3", "/proxy.py"]
