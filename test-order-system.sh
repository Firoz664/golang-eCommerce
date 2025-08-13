#!/bin/bash
BASE_URL=http://localhost:8090
ACCESS_TOKEN=""

echo "🛒 Testing Order Management System"
echo "=================================="

# Function to login and get token
login_user() {
    local email=$1
    local password=$2
    
    echo "🔐 Logging in user: $email"
    
    response=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"$email\",\"password\":\"$password\"}")
    
    if echo "$response" | jq -e '.data.accessToken' > /dev/null; then
        ACCESS_TOKEN=$(echo "$response" | jq -r '.data.accessToken')
        echo "✅ Login successful"
        return 0
    else
        echo "❌ Login failed: $response"
        return 1
    fi
}

# Function to get products
get_products() {
    echo "📦 Fetching products"
    
    response=$(curl -s "$BASE_URL/api/v1/products?limit=5")
    if echo "$response" | jq -e '.data.products[0].id' > /dev/null; then
        PRODUCT_ID=$(echo "$response" | jq -r '.data.products[0].id')
        echo "✅ Found products. Using product ID: $PRODUCT_ID"
        return 0
    else
        echo "❌ No products found: $response"
        return 1
    fi
}

# Function to add item to cart
add_to_cart() {
    echo "🛒 Adding item to cart"
    
    response=$(curl -s -X POST "$BASE_URL/api/v1/cart/items" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $ACCESS_TOKEN" \
        -d "{\"productId\":\"$PRODUCT_ID\",\"quantity\":2}")
    
    if echo "$response" | jq -e '.data.items[0]' > /dev/null; then
        echo "✅ Item added to cart successfully"
        echo "$response" | jq '.data | {total: .total, itemCount: .itemCount}'
        return 0
    else
        echo "❌ Failed to add item to cart: $response"
        return 1
    fi
}

# Function to get cart
get_cart() {
    echo "👀 Getting cart contents"
    
    response=$(curl -s -H "Authorization: Bearer $ACCESS_TOKEN" \
        "$BASE_URL/api/v1/cart")
    
    if echo "$response" | jq -e '.data.items' > /dev/null; then
        echo "✅ Cart retrieved successfully"
        echo "$response" | jq '.data | {total: .total, itemCount: .itemCount, items: .items | length}'
        return 0
    else
        echo "❌ Failed to get cart: $response"
        return 1
    fi
}

# Function to create order
create_order() {
    echo "📋 Creating order"
    
    response=$(curl -s -X POST "$BASE_URL/api/v1/orders" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $ACCESS_TOKEN" \
        -d '{
            "shippingAddress": {
                "street": "123 Test Street",
                "city": "Test City",
                "state": "Test State",
                "postalCode": "12345",
                "country": "USA",
                "phone": "+1234567890"
            },
            "paymentMethod": "card",
            "notes": "Test order from order management system"
        }')
    
    if echo "$response" | jq -e '.data.id' > /dev/null; then
        ORDER_ID=$(echo "$response" | jq -r '.data.id')
        ORDER_NUMBER=$(echo "$response" | jq -r '.data.orderNumber')
        echo "✅ Order created successfully"
        echo "   Order ID: $ORDER_ID"
        echo "   Order Number: $ORDER_NUMBER"
        echo "$response" | jq '.data | {status: .status, total: .total, items: (.items | length)}'
        return 0
    else
        echo "❌ Failed to create order: $response"
        return 1
    fi
}

# Function to get user orders
get_user_orders() {
    echo "📋 Getting user orders"
    
    response=$(curl -s -H "Authorization: Bearer $ACCESS_TOKEN" \
        "$BASE_URL/api/v1/orders?limit=5")
    
    if echo "$response" | jq -e '.data.orders' > /dev/null; then
        order_count=$(echo "$response" | jq '.data.orders | length')
        echo "✅ Retrieved $order_count orders"
        echo "$response" | jq '.data.orders[] | {orderNumber: .orderNumber, status: .status, total: .total}'
        return 0
    else
        echo "❌ Failed to get orders: $response"
        return 1
    fi
}

# Function to get specific order
get_order() {
    echo "🔍 Getting specific order: $ORDER_ID"
    
    response=$(curl -s -H "Authorization: Bearer $ACCESS_TOKEN" \
        "$BASE_URL/api/v1/orders/$ORDER_ID")
    
    if echo "$response" | jq -e '.data.id' > /dev/null; then
        echo "✅ Order retrieved successfully"
        echo "$response" | jq '.data | {orderNumber: .orderNumber, status: .status, total: .total, paymentStatus: .paymentInfo.status}'
        return 0
    else
        echo "❌ Failed to get order: $response"
        return 1
    fi
}

# Function to process payment
process_payment() {
    echo "💳 Processing payment for order: $ORDER_ID"
    
    response=$(curl -s -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/payment" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $ACCESS_TOKEN" \
        -d '{
            "transactionId": "TXN-'$(date +%s)'",
            "success": true
        }')
    
    if echo "$response" | jq -e '.message' > /dev/null; then
        echo "✅ Payment processed successfully"
        echo "$response" | jq '.message'
        return 0
    else
        echo "❌ Failed to process payment: $response"
        return 1
    fi
}

# Main test execution
echo "Starting comprehensive order management system test..."
echo ""

# Use an existing user or create one
if login_user "testuser@example.com" "TestPass123!"; then
    echo ""
    
    if get_products; then
        echo ""
        
        if add_to_cart; then
            echo ""
            
            if get_cart; then
                echo ""
                
                if create_order; then
                    echo ""
                    
                    if get_user_orders; then
                        echo ""
                        
                        if get_order; then
                            echo ""
                            
                            if process_payment; then
                                echo ""
                                echo "🎉 All Order Management System tests passed!"
                                echo "✅ Cart Management: Working"
                                echo "✅ Order Creation: Working" 
                                echo "✅ Order Retrieval: Working"
                                echo "✅ Payment Processing: Working"
                            fi
                        fi
                    fi
                fi
            fi
        fi
    fi
else
    echo "Cannot proceed without authentication"
    exit 1
fi