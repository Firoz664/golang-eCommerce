#\!/bin/bash
BASE_URL=http://localhost:8090
DURATION=30
CONCURRENT_USERS=10

# Function to simulate user behavior
simulate_user() {
    local user_id=$1
    local end_time=$(($(date +%s) + DURATION))
    local request_count=0
    
    echo "User $user_id started"
    
    while [ $(date +%s) -lt $end_time ]; do
        # Health check
        curl -s $BASE_URL/health > /dev/null
        
        # Products endpoint
        curl -s $BASE_URL/api/v1/products > /dev/null
        
        # Login attempt
        curl -s -X POST $BASE_URL/api/v1/auth/login \
          -H "Content-Type: application/json" \
          -d '{"email":"test@example.com","password":"TestPass123\!"}' > /dev/null
        
        request_count=$((request_count + 3))
        sleep 0.5
    done
    
    echo "User $user_id completed $request_count requests"
}

# Start concurrent users
echo "Starting $CONCURRENT_USERS concurrent users for $DURATION seconds..."
for i in $(seq 1 $CONCURRENT_USERS); do
    simulate_user $i &
done

# Wait for all to complete
wait
echo "Load test completed\!"
