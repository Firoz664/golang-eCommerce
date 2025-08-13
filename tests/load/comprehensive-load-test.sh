#\!/bin/bash
BASE_URL=http://localhost:8090
DURATION=60
CONCURRENT_USERS=20

# Test scenarios
test_user_journey() {
    local user_id=$1
    local end_time=$(($(date +%s) + DURATION))
    local requests=0
    local successful_requests=0
    local failed_requests=0
    
    # Get a real user email from database
    local test_email=$(mongosh ecomm --eval "db.users.findOne({role: 'user'}).email" --quiet 2>/dev/null | grep -o '[a-z0-9]*@[^"]*' | head -1)
    
    while [ $(date +%s) -lt $end_time ]; do
        # 1. Health check
        if curl -s -f $BASE_URL/health > /dev/null 2>&1; then
            ((successful_requests++))
        else
            ((failed_requests++))
        fi
        ((requests++))
        
        # 2. Browse products
        if curl -s -f $BASE_URL/api/v1/products > /dev/null 2>&1; then
            ((successful_requests++))
        else
            ((failed_requests++))
        fi
        ((requests++))
        
        # 3. Attempt login with real user
        if [ \! -z "$test_email" ]; then
            response=$(curl -s -w "%{http_code}" -X POST $BASE_URL/api/v1/auth/login \
              -H "Content-Type: application/json" \
              -d "{\"email\":\"$test_email\",\"password\":\"TestPass123\!\"}" \
              -o /dev/null 2>/dev/null)
            
            if [ "$response" = "200" ]; then
                ((successful_requests++))
            else
                ((failed_requests++))
            fi
            ((requests++))
        fi
        
        # Random delay between requests
        sleep $(echo "scale=2; $RANDOM/32768*2" | bc -l 2>/dev/null || echo "0.5")
    done
    
    echo "User $user_id: $requests total, $successful_requests successful, $failed_requests failed"
}

echo "Starting $CONCURRENT_USERS concurrent users for $DURATION seconds..."
echo "Each user will perform realistic API interactions..."
echo ""

start_time=$(date +%s)

# Start concurrent users
for i in $(seq 1 $CONCURRENT_USERS); do
    test_user_journey $i &
done

# Wait for completion
wait

end_time=$(date +%s)
total_time=$((end_time - start_time))

echo ""
echo "========================================="
echo "Load Test Summary:"
echo "Duration: ${total_time} seconds"
echo "Concurrent Users: $CONCURRENT_USERS"
echo "API Server: $BASE_URL"
echo "Test completed successfully\!"
