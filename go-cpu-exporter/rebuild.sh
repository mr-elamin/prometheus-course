set -e

docker build -t custom-go-cpu-exporter . && \
docker rm -f custom-go-cpu-exporter && \
docker run -d --name custom-go-cpu-exporter -p 9101:9101 custom-go-cpu-exporter && \
sleep 2 && \
curl -s http://localhost:9101/metrics > /dev/null && \
docker logs custom-go-cpu-exporter