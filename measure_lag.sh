#!/bin/bash
# Write a value with a timestamp, then immediately read from replica
TIMESTAMP=$(date +%s%N)  # nanoseconds
redis-cli set lag-test "$TIMESTAMP" > /dev/null

# Read from each replica and compare
for PORT in 7004 7005 7006; do
    VAL=$(redis-cli -p $PORT get lag-test)
    if [ "$VAL" = "$TIMESTAMP" ]; then
        echo "replica :$PORT — in sync"
    else
        echo "replica :$PORT — lagging (got '$VAL', expected '$TIMESTAMP')"
    fi
done