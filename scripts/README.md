# Database Scripts

This directory contains utility scripts for database operations, data generation, and testing support.

## 📁 Files Overview

| File | Language | Purpose |
|------|----------|---------|
| `insert-users.go` | Go | High-performance bulk user insertion |
| `insert-users.js` | Node.js | Flexible bulk user insertion with detailed progress |
| `run-user-insertion.sh` | Shell | Unified script runner with presets |
| `package.json` | JSON | Node.js dependencies and scripts |

## 🚀 Quick Start

### Option 1: Using the Shell Script Runner (Recommended)

```bash
# Navigate to scripts directory
cd scripts/

# Install dependencies (for Node.js script)
npm install

# Insert 100,000 users (default)
./run-user-insertion.sh

# Quick test with 1,000 users
./run-user-insertion.sh --small

# Fast insertion with optimized settings
./run-user-insertion.sh --large --fast
```

### Option 2: Direct Node.js Execution

```bash
# Install dependencies
npm install

# Run with default settings (100k users)
node insert-users.js

# Custom parameters
node insert-users.js --users 50000 --batch 1000 --concurrency 15
```

### Option 3: Go Script Execution

```bash
# Run Go script (from project root)
cd ..
go run scripts/insert-users.go
```

## ⚙️ Configuration Options

### Command Line Arguments

| Argument | Description | Default |
|----------|-------------|---------|
| `--users <number>` | Number of users to insert | 100,000 |
| `--batch <number>` | Batch size for insertions | 1,000 |
| `--concurrency <number>` | Concurrent operations | 10 |
| `--database <name>` | Database name | ecommerce |
| `--mongo <uri>` | MongoDB connection URI | mongodb://localhost:27017 |
| `--password <pass>` | Default password for users | TestPass123! |

### Preset Options

| Preset | Users | Description |
|--------|-------|-------------|
| `--small` | 1,000 | Quick testing |
| `--medium` | 10,000 | Medium dataset |
| `--large` | 100,000 | Full test dataset |
| `--xl` | 500,000 | Stress testing |
| `--fast` | - | Optimized settings (batch=2000, concurrency=20) |

### Environment Variables

```bash
export MONGO_URI="mongodb://localhost:27017"
export DB_NAME="ecommerce"
export TOTAL_USERS=100000
export BATCH_SIZE=1000
export CONCURRENCY=10
export DEFAULT_PASSWORD="TestPass123!"
```

## 📊 Performance Characteristics

### Node.js Script Performance
- **Throughput**: 1,000-3,000 users/second
- **Memory Usage**: ~100-200MB
- **Concurrency**: Configurable (1-50)
- **Best For**: Flexibility and detailed progress reporting

### Go Script Performance
- **Throughput**: 2,000-5,000 users/second
- **Memory Usage**: ~50-100MB
- **Concurrency**: Worker pool based
- **Best For**: Maximum performance and efficiency

### Recommended Settings

| Dataset Size | Batch Size | Concurrency | Est. Time |
|--------------|------------|-------------|-----------|
| 1,000 users | 100 | 5 | 1-2 seconds |
| 10,000 users | 500 | 10 | 10-30 seconds |
| 100,000 users | 1,000 | 10 | 2-5 minutes |
| 500,000 users | 2,000 | 20 | 5-15 minutes |

## 🎯 Generated User Data

### User Schema
```javascript
{
  email: "username1234567890@domain.com",     // Unique email
  password: "$2b$10$...",                     // Bcrypt hashed
  first_name: "RandomFirstName",              // From predefined list
  last_name: "RandomLastName",                // From predefined list
  phone: "+919876543210",                     // Random phone number
  role: "user",                               // 95% user, 5% admin
  is_active: true,                            // 95% active
  email_verified: true,                       // 80% verified
  mfa_enabled: false,                         // 20% enabled
  created_at: "2023-12-01T10:30:00.000Z",
  updated_at: "2023-12-01T10:30:00.000Z"
}
```

### Data Characteristics
- **Unique Emails**: Guaranteed using timestamp + random string
- **Realistic Names**: 50+ first names, 50+ last names from various cultures
- **Phone Numbers**: International format with various country codes
- **Passwords**: All users have same hashed password for testing
- **Distributions**: Realistic percentages for active, verified, admin users

## 🔧 Usage Examples

### Example 1: Development Setup
```bash
# Quick setup for development with 1k users
./run-user-insertion.sh --small
```

### Example 2: Load Testing Preparation
```bash
# Insert 100k users for comprehensive load testing
./run-user-insertion.sh --large --fast
```

### Example 3: Staging Environment
```bash
# Insert into staging database
./run-user-insertion.sh --users 50000 --database ecommerce_staging
```

### Example 4: Custom MongoDB Instance
```bash
# Connect to remote MongoDB
./run-user-insertion.sh --mongo "mongodb://user:pass@remote-host:27017" --database production_test
```

### Example 5: Performance Testing
```bash
# Maximum performance settings
CONCURRENCY=25 BATCH_SIZE=2500 ./run-user-insertion.sh --xl
```

## 📈 Monitoring and Verification

### Real-time Progress
Both scripts provide real-time progress updates:
- Progress percentage
- Insertion rate (users/second)
- Estimated time to completion
- Batch completion status

### Verification Commands

```bash
# Check total user count
mongosh mongodb://localhost:27017/ecommerce --eval "db.users.countDocuments()"

# Check user distribution
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.users.aggregate([
    { \$group: { _id: '\$role', count: { \$sum: 1 } } }
  ])
"

# Check recent insertions
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.users.find().sort({created_at: -1}).limit(5).pretty()
"

# Check email uniqueness
mongosh mongodb://localhost:27017/ecommerce --eval "
  var total = db.users.countDocuments();
  var unique = db.users.distinct('email').length;
  print('Total: ' + total + ', Unique emails: ' + unique);
"
```

## 🛡️ Database Indexes

The scripts automatically create optimized indexes:

```javascript
// Unique index on email (prevents duplicates)
{ email: 1 } // unique: true

// Performance indexes
{ created_at: -1 }           // For date-based queries
{ role: 1, is_active: 1 }    // For user filtering
{ email_verified: 1 }        // For verification status
```

## 🚨 Troubleshooting

### Common Issues

#### 1. Connection Refused
```bash
# Check MongoDB is running
sudo systemctl status mongod

# Start MongoDB if not running
sudo systemctl start mongod
```

#### 2. Duplicate Key Errors
```bash
# Check for existing users with same emails
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.users.findOne({email: /test/})
"

# Clear test users if needed
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.users.deleteMany({email: /test/})
"
```

#### 3. Memory Issues
```bash
# Reduce batch size and concurrency
./run-user-insertion.sh --users 100000 --batch 500 --concurrency 5

# Monitor system resources
top -p $(pgrep -f "node\|go")
```

#### 4. Slow Performance
```bash
# Check MongoDB performance
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.runCommand({serverStatus: 1}).connections
"

# Optimize settings
./run-user-insertion.sh --fast  # Use optimized settings
```

### Performance Tuning

#### MongoDB Optimization
```javascript
// Increase write concern for better performance
db.adminCommand({setParameter: 1, journalCommitInterval: 200})

// Increase operation timeout
db.adminCommand({setParameter: 1, maxTimeMS: 300000})
```

#### System Resources
```bash
# Check available memory
free -h

# Monitor disk I/O
iostat -x 1

# Check MongoDB logs
tail -f /var/log/mongodb/mongod.log
```

## 🔄 Integration with Load Testing

### Preparation for Load Tests
```bash
# 1. Insert test users
./run-user-insertion.sh --large

# 2. Verify user count
mongosh mongodb://localhost:27017/ecommerce --eval "print('Users:', db.users.countDocuments())"

# 3. Run load tests
cd ../tests/load
./run-comprehensive-test.sh load
```

### Test User Credentials
All generated users have the same password for load testing:
- **Password**: `TestPass123!`
- **Email Format**: `username{timestamp}@domain.com`
- **Login**: Use any generated email with the above password

## 📝 Maintenance

### Cleanup Commands
```bash
# Remove all test users (be careful!)
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.users.deleteMany({})
"

# Remove only generated test users
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.users.deleteMany({
    email: { \$regex: /^[a-z0-9]{8}[0-9]{13}@/ }
  })
"

# Reset collection with indexes
mongosh mongodb://localhost:27017/ecommerce --eval "
  db.users.drop();
  db.createCollection('users');
"
```

### Backup Before Large Operations
```bash
# Backup before inserting
mongodump --db ecommerce --collection users --out backup/

# Restore if needed
mongorestore --db ecommerce --collection users backup/ecommerce/users.bson
```

## 🎯 Best Practices

### For Development
- Use `--small` for quick iterations
- Regular cleanup of test data
- Use separate test database

### For Testing
- Use `--large` for comprehensive testing
- Monitor system resources during insertion
- Verify data integrity after insertion

### For Production Preparation
- Test with production-like data volumes
- Monitor performance characteristics
- Document optimal settings for your environment

## 📞 Support

### Script Help
```bash
# Show detailed help
./run-user-insertion.sh --help
node insert-users.js --help
```

### Debugging
```bash
# Enable verbose logging
DEBUG=* node insert-users.js

# Check system resources
./run-user-insertion.sh --users 1000  # Test with small dataset first
```

This scripts directory provides flexible, high-performance tools for generating realistic test data to support comprehensive load testing and development workflows.