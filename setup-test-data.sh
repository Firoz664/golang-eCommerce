#!/bin/bash
BASE_URL=http://localhost:8090

echo "🔧 Setting up test data for Order Management System"
echo "=================================================="

# Register a test user
echo "👤 Creating test user..."
curl -s -X POST "$BASE_URL/api/v1/auth/register" \
    -H "Content-Type: application/json" \
    -d '{
        "email": "testuser@example.com",
        "password": "TestPass123!",
        "firstName": "Test",
        "lastName": "User"
    }' | jq .

echo ""

# Login as admin to create products (using existing admin user)
echo "🔐 Logging in as admin..."
ADMIN_TOKEN=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"email":"cc8c8b131755066977534@inbox.com","password":"TestPass123!"}' | \
    jq -r '.data.accessToken // empty')

if [ -n "$ADMIN_TOKEN" ]; then
    echo "✅ Admin login successful"
    
    # Create test products
    echo "📦 Creating test products..."
    
    product1=$(curl -s -X POST "$BASE_URL/api/v1/products" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $ADMIN_TOKEN" \
        -d '{
            "name": "Test Laptop",
            "description": "High-performance laptop for testing",
            "price": 999.99,
            "category": "Electronics",
            "brand": "TestBrand",
            "sku": "TEST-LAPTOP-001",
            "stock": 50
        }')
    
    if echo "$product1" | jq -e '.data.id' > /dev/null; then
        echo "✅ Product 1 created successfully"
        PRODUCT_ID_1=$(echo "$product1" | jq -r '.data.id')
    else
        echo "❌ Failed to create product 1"
    fi
    
    product2=$(curl -s -X POST "$BASE_URL/api/v1/products" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $ADMIN_TOKEN" \
        -d '{
            "name": "Test Phone",
            "description": "Smartphone for testing orders",
            "price": 599.99,
            "category": "Electronics",
            "brand": "TestBrand",
            "sku": "TEST-PHONE-001",
            "stock": 100
        }')
    
    if echo "$product2" | jq -e '.data.id' > /dev/null; then
        echo "✅ Product 2 created successfully"
        PRODUCT_ID_2=$(echo "$product2" | jq -r '.data.id')
    else
        echo "❌ Failed to create product 2"
    fi
    
    echo ""
    echo "📋 Test data setup complete!"
    echo "User: testuser@example.com / TestPass123!"
    echo "Products available for testing cart and orders"
    
else
    echo "❌ Could not authenticate as admin to create products"
fi