echo "Starting 3-node cluster..."

# Each node gets its own port and its own AOF file
PORT=7001 AOF=aof-node-a.log go run . &
PORT=7002 AOF=aof-node-b.log go run . &
PORT=7003 AOF=aof-node-c.log go run . &

echo "Nodes starting on :7001, :7002, :7003"
echo "Starting proxy on :6379..."
sleep 1

go run cmd/proxy/main.go