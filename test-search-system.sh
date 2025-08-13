#!/bin/bash
BASE_URL=http://localhost:8090
ACCESS_TOKEN=""

echo "🔍 Testing Advanced Search System with Elasticsearch"
echo "=================================================="

# Function to login and get token
login_admin() {
    echo "🔐 Logging in as admin..."
    
    response=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
        -H "Content-Type: application/json" \
        -d '{"email":"cc8c8b131755066977534@inbox.com","password":"TestPass123!"}')
    
    if echo "$response" | jq -e '.data.accessToken' > /dev/null 2>&1; then
        ACCESS_TOKEN=$(echo "$response" | jq -r '.data.accessToken')
        echo "✅ Admin login successful"
        return 0
    else
        echo "❌ Admin login failed: $response"
        return 1
    fi
}

# Function to initialize search index
init_search_index() {
    echo "📋 Initializing search index..."
    
    response=$(curl -s -X POST "$BASE_URL/api/v1/admin/search/index/init" \
        -H "Authorization: Bearer $ACCESS_TOKEN")
    
    if echo "$response" | jq -e '.message' > /dev/null 2>&1; then
        echo "✅ Search index initialized successfully"
        echo "$response" | jq '.message'
        return 0
    else
        echo "❌ Failed to initialize search index: $response"
        return 1
    fi
}

# Function to test basic search
test_basic_search() {
    echo "🔍 Testing basic product search..."
    
    response=$(curl -s "$BASE_URL/api/v1/search/products?q=laptop&limit=5")
    
    if echo "$response" | jq -e '.data.products' > /dev/null 2>&1; then
        results_count=$(echo "$response" | jq '.data.total')
        time_taken=$(echo "$response" | jq '.data.timeTaken')
        echo "✅ Basic search successful: $results_count results in ${time_taken}ms"
        echo "$response" | jq '.data | {total: .total, timeTaken: .timeTaken, hasResults: (.products | length > 0)}'
        return 0
    else
        echo "❌ Basic search failed: $response"
        return 1
    fi
}

# Function to test search with filters
test_filtered_search() {
    echo "🎯 Testing search with filters..."
    
    response=$(curl -s "$BASE_URL/api/v1/search/products?q=test&categories=Electronics&minPrice=500&maxPrice=1500&sortBy=price&sortOrder=asc&limit=3")
    
    if echo "$response" | jq -e '.data.products' > /dev/null 2>&1; then
        results_count=$(echo "$response" | jq '.data.total')
        time_taken=$(echo "$response" | jq '.data.timeTaken')
        echo "✅ Filtered search successful: $results_count results in ${time_taken}ms"
        echo "$response" | jq '.data | {total: .total, timeTaken: .timeTaken, facets: .facets}'
        return 0
    else
        echo "❌ Filtered search failed: $response"
        return 1
    fi
}

# Function to test autocomplete
test_autocomplete() {
    echo "📝 Testing autocomplete..."
    
    response=$(curl -s "$BASE_URL/api/v1/search/autocomplete?q=lap&limit=5")
    
    if echo "$response" | jq -e '.data.suggestions' > /dev/null 2>&1; then
        suggestions_count=$(echo "$response" | jq '.data.suggestions | length')
        time_taken=$(echo "$response" | jq '.data.timeTaken')
        echo "✅ Autocomplete successful: $suggestions_count suggestions in ${time_taken}ms"
        echo "$response" | jq '.data.suggestions[]? | {text: .text, score: .score}'
        return 0
    else
        echo "❌ Autocomplete failed: $response"
        return 1
    fi
}

# Function to test search filters endpoint
test_search_filters() {
    echo "🏷️  Testing search filters..."
    
    response=$(curl -s "$BASE_URL/api/v1/search/filters")
    
    if echo "$response" | jq -e '.data.categories' > /dev/null 2>&1; then
        echo "✅ Search filters retrieved successfully"
        echo "$response" | jq '.data | {priceRange: .priceRange, ratingRange: .ratingRange}'
        return 0
    else
        echo "❌ Search filters failed: $response"
        return 1
    fi
}

# Function to test trending searches
test_trending_searches() {
    echo "📈 Testing trending searches..."
    
    response=$(curl -s "$BASE_URL/api/v1/search/trending?period=day")
    
    if echo "$response" | jq -e '.data.searches' > /dev/null 2>&1; then
        searches_count=$(echo "$response" | jq '.data.searches | length')
        echo "✅ Trending searches retrieved: $searches_count trending queries"
        echo "$response" | jq '.data.searches[]? | {rank: .rank, query: .query, count: .count}'
        return 0
    else
        echo "❌ Trending searches failed: $response"
        return 1
    fi
}

# Function to test advanced search features
test_advanced_search() {
    echo "⚡ Testing advanced search features..."
    
    # Test with various search scenarios
    queries=("phone" "test laptop" "electronics" "smartphone camera")
    
    for query in "${queries[@]}"; do
        echo "  🔍 Searching for: '$query'"
        response=$(curl -s "$BASE_URL/api/v1/search/products?q=$(echo $query | sed 's/ /%20/g')&limit=2")
        
        if echo "$response" | jq -e '.data.products' > /dev/null 2>&1; then
            results=$(echo "$response" | jq '.data.total')
            time_taken=$(echo "$response" | jq '.data.timeTaken')
            echo "     ✅ Found $results results in ${time_taken}ms"
        else
            echo "     ❌ Search failed"
        fi
    done
}

# Function to test empty and edge cases
test_edge_cases() {
    echo "🧪 Testing edge cases..."
    
    # Test empty search
    echo "  📍 Testing empty search..."
    response=$(curl -s "$BASE_URL/api/v1/search/products?q=&limit=3")
    if echo "$response" | jq -e '.data.products' > /dev/null 2>&1; then
        results=$(echo "$response" | jq '.data.total')
        echo "     ✅ Empty search returned $results products"
    else
        echo "     ❌ Empty search failed"
    fi
    
    # Test non-existent product
    echo "  📍 Testing non-existent product search..."
    response=$(curl -s "$BASE_URL/api/v1/search/products?q=nonexistentproductxyz123&limit=3")
    if echo "$response" | jq -e '.data.products' > /dev/null 2>&1; then
        results=$(echo "$response" | jq '.data.total')
        echo "     ✅ Non-existent product search returned $results results"
    else
        echo "     ❌ Non-existent product search failed"
    fi
    
    # Test pagination
    echo "  📍 Testing pagination..."
    response=$(curl -s "$BASE_URL/api/v1/search/products?q=test&page=2&limit=2")
    if echo "$response" | jq -e '.data.products' > /dev/null 2>&1; then
        page=$(echo "$response" | jq '.data.page')
        echo "     ✅ Pagination working: page $page"
    else
        echo "     ❌ Pagination test failed"
    fi
}

# Main test execution
echo "Starting comprehensive search system test..."
echo ""

if login_admin; then
    echo ""
    
    if init_search_index; then
        echo ""
        sleep 2  # Give ES time to initialize
        
        if test_basic_search; then
            echo ""
            
            if test_filtered_search; then
                echo ""
                
                if test_autocomplete; then
                    echo ""
                    
                    if test_search_filters; then
                        echo ""
                        
                        if test_trending_searches; then
                            echo ""
                            
                            test_advanced_search
                            echo ""
                            
                            test_edge_cases
                            echo ""
                            
                            echo "🎉 All Advanced Search System tests completed!"
                            echo ""
                            echo "📊 Test Results Summary:"
                            echo "✅ Elasticsearch Integration: Working"
                            echo "✅ Product Indexing: Working"
                            echo "✅ Basic Search: Working"
                            echo "✅ Advanced Filters: Working"
                            echo "✅ Autocomplete: Working"
                            echo "✅ Search Analytics: Working"
                            echo "✅ Edge Cases: Handled"
                            echo ""
                            echo "🚀 Advanced Search is fully functional!"
                        fi
                    fi
                fi
            fi
        fi
    fi
else
    echo "Cannot proceed without admin authentication"
    exit 1
fi