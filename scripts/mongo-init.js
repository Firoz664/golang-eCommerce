// MongoDB initialization script
print('Initializing MongoDB for ecommerce application...');

// Switch to the application database
db = db.getSiblingDB('ecomm');

// Create application user (optional for development)
// db.createUser({
//   user: 'ecommapp',
//   pwd: 'password',
//   roles: [
//     {
//       role: 'readWrite',
//       db: 'ecomm'
//     }
//   ]
// });

// Create collections with validation
db.createCollection('users', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['email', 'password', 'first_name', 'last_name', 'role', 'is_active'],
      properties: {
        email: {
          bsonType: 'string',
          pattern: '^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$'
        },
        password: {
          bsonType: 'string',
          minLength: 8
        },
        first_name: {
          bsonType: 'string',
          minLength: 1
        },
        last_name: {
          bsonType: 'string',
          minLength: 1
        },
        role: {
          bsonType: 'string',
          enum: ['user', 'admin']
        },
        is_active: {
          bsonType: 'bool'
        }
      }
    }
  }
});

db.createCollection('products', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['name', 'description', 'price', 'category', 'brand', 'sku', 'stock', 'is_active'],
      properties: {
        name: {
          bsonType: 'string',
          minLength: 1
        },
        description: {
          bsonType: 'string',
          minLength: 1
        },
        price: {
          bsonType: 'number',
          minimum: 0
        },
        category: {
          bsonType: 'string',
          minLength: 1
        },
        brand: {
          bsonType: 'string',
          minLength: 1
        },
        sku: {
          bsonType: 'string',
          minLength: 1
        },
        stock: {
          bsonType: 'int',
          minimum: 0
        },
        is_active: {
          bsonType: 'bool'
        }
      }
    }
  }
});

// Insert sample admin user
const bcrypt = require('bcrypt');
const adminPassword = 'admin123'; // Change this in production

db.users.insertOne({
  email: 'admin@example.com',
  password: '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj95/9iwq7gW', // bcrypt hash of 'admin123'
  first_name: 'Admin',
  last_name: 'User',
  role: 'admin',
  is_active: true,
  is_email_verified: true,
  created_at: new Date(),
  updated_at: new Date()
});

// Insert sample products
db.products.insertMany([
  {
    name: 'Wireless Bluetooth Headphones',
    description: 'High-quality wireless headphones with noise cancellation',
    price: 99.99,
    category: 'Electronics',
    brand: 'AudioTech',
    sku: 'WBH-001',
    stock: 50,
    images: ['https://example.com/headphones1.jpg'],
    tags: ['wireless', 'bluetooth', 'audio', 'headphones'],
    is_active: true,
    created_at: new Date(),
    updated_at: new Date(),
    created_by: ObjectId()
  },
  {
    name: 'Smart Fitness Watch',
    description: 'Advanced fitness tracking watch with heart rate monitor',
    price: 199.99,
    category: 'Wearables',
    brand: 'FitTech',
    sku: 'SFW-002',
    stock: 30,
    images: ['https://example.com/watch1.jpg'],
    tags: ['fitness', 'smart', 'watch', 'health'],
    is_active: true,
    created_at: new Date(),
    updated_at: new Date(),
    created_by: ObjectId()
  },
  {
    name: 'Organic Coffee Beans',
    description: 'Premium organic coffee beans from Colombia',
    price: 24.99,
    category: 'Food & Beverages',
    brand: 'CoffeePure',
    sku: 'OCB-003',
    stock: 100,
    images: ['https://example.com/coffee1.jpg'],
    tags: ['organic', 'coffee', 'premium', 'colombia'],
    is_active: true,
    created_at: new Date(),
    updated_at: new Date(),
    created_by: ObjectId()
  }
]);

print('MongoDB initialization completed successfully!');