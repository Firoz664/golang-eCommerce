#!/usr/bin/env node

const { MongoClient } = require('mongodb');
const bcrypt = require('bcrypt');
const crypto = require('crypto');

// Configuration
const CONFIG = {
  mongoURI: process.env.MONGO_URI || 'mongodb://localhost:27017',
  databaseName: process.env.DB_NAME || 'ecommerce',
  collectionName: 'users',
  totalUsers: parseInt(process.env.TOTAL_USERS) || 100000,
  batchSize: parseInt(process.env.BATCH_SIZE) || 1000,
  concurrency: parseInt(process.env.CONCURRENCY) || 10,
  password: process.env.DEFAULT_PASSWORD || 'TestPass123!',
};

// Random data pools
const FIRST_NAMES = [
  'Aarav', 'Vivaan', 'Aditya', 'Vihaan', 'Arjun', 'Sai', 'Reyansh', 'Ayaan', 'Krishna', 'Ishaan',
  'Shaurya', 'Atharv', 'Advik', 'Pranav', 'Vedant', 'Aadhya', 'Ananya', 'Diya', 'Ira', 'Pihu',
  'Prisha', 'Anvi', 'Riya', 'Navya', 'Myra', 'Sara', 'Aanya', 'Pari', 'Kavya', 'Alisha',
  'John', 'David', 'Michael', 'James', 'Robert', 'William', 'Richard', 'Joseph', 'Thomas', 'Christopher',
  'Sarah', 'Jessica', 'Emily', 'Ashley', 'Amanda', 'Stephanie', 'Jennifer', 'Nicole', 'Rachel', 'Heather',
  'Alex', 'Sam', 'Jordan', 'Casey', 'Morgan', 'Taylor', 'Riley', 'Avery', 'Quinn', 'Sage',
];

const LAST_NAMES = [
  'Sharma', 'Verma', 'Singh', 'Kumar', 'Gupta', 'Agarwal', 'Jain', 'Bansal', 'Goyal', 'Mittal',
  'Patel', 'Shah', 'Mehta', 'Desai', 'Modi', 'Joshi', 'Pandya', 'Trivedi', 'Vyas', 'Dave',
  'Smith', 'Johnson', 'Williams', 'Brown', 'Jones', 'Garcia', 'Miller', 'Davis', 'Rodriguez', 'Martinez',
  'Hernandez', 'Lopez', 'Gonzalez', 'Wilson', 'Anderson', 'Thomas', 'Taylor', 'Moore', 'Jackson', 'Martin',
  'Lee', 'Perez', 'Thompson', 'White', 'Harris', 'Sanchez', 'Clark', 'Ramirez', 'Lewis', 'Robinson',
];

const EMAIL_DOMAINS = [
  'gmail.com', 'yahoo.com', 'hotmail.com', 'outlook.com', 'icloud.com',
  'protonmail.com', 'zoho.com', 'yandex.com', 'mail.com', 'aol.com',
  'fastmail.com', 'tutanota.com', 'gmx.com', 'live.com', 'msn.com',
  'rediffmail.com', 'inbox.com', 'rocketmail.com', 'yahoo.co.in', 'gmail.co.in',
];

// Utility functions
const randomChoice = (array) => array[Math.floor(Math.random() * array.length)];

const randomInt = (min, max) => Math.floor(Math.random() * (max - min + 1)) + min;

const generateRandomString = (length = 8) => {
  return crypto.randomBytes(length).toString('hex').substring(0, length);
};

const generateUniqueEmail = () => {
  const username = generateRandomString(8);
  const timestamp = Date.now();
  const domain = randomChoice(EMAIL_DOMAINS);
  return `${username}${timestamp}@${domain}`;
};

const generatePhoneNumber = () => {
  const countryCode = randomChoice(['+91', '+1', '+44', '+61', '+33', '+49']);
  const number = randomInt(1000000000, 9999999999);
  return `${countryCode}${number}`;
};

const hashPassword = async (password) => {
  const saltRounds = 10;
  return await bcrypt.hash(password, saltRounds);
};

// Generate a single user
const generateUser = async (hashedPassword) => {
  const now = new Date();
  
  return {
    email: generateUniqueEmail(),
    password: hashedPassword,
    first_name: randomChoice(FIRST_NAMES),
    last_name: randomChoice(LAST_NAMES),
    phone: generatePhoneNumber(),
    role: Math.random() < 0.05 ? 'admin' : 'user', // 5% admins
    is_active: Math.random() < 0.95, // 95% active
    email_verified: Math.random() < 0.8, // 80% verified
    mfa_enabled: Math.random() < 0.2, // 20% with MFA
    created_at: now,
    updated_at: now,
  };
};

// Create database indexes
const createIndexes = async (collection) => {
  console.log('📋 Creating database indexes...');
  
  try {
    await collection.createIndex({ email: 1 }, { unique: true });
    await collection.createIndex({ created_at: -1 });
    await collection.createIndex({ role: 1, is_active: 1 });
    await collection.createIndex({ email_verified: 1 });
    
    console.log('✅ Database indexes created successfully');
  } catch (error) {
    console.error('❌ Failed to create indexes:', error.message);
    throw error;
  }
};

// Insert a batch of users
const insertBatch = async (collection, users, batchNumber) => {
  try {
    const result = await collection.insertMany(users, { ordered: false });
    console.log(`✅ Batch ${batchNumber}: Inserted ${result.insertedCount} users`);
    return result.insertedCount;
  } catch (error) {
    // Handle duplicate key errors gracefully
    if (error.code === 11000) {
      const insertedCount = error.result ? error.result.insertedCount : 0;
      console.log(`⚠️  Batch ${batchNumber}: Inserted ${insertedCount} users (some duplicates skipped)`);
      return insertedCount;
    }
    throw error;
  }
};

// Progress tracking
class ProgressTracker {
  constructor(total) {
    this.total = total;
    this.completed = 0;
    this.startTime = Date.now();
    this.lastUpdate = Date.now();
  }
  
  update(count) {
    this.completed += count;
    const now = Date.now();
    
    // Update progress every 5 seconds or when completed
    if (now - this.lastUpdate > 5000 || this.completed >= this.total) {
      const progress = (this.completed / this.total * 100).toFixed(1);
      const elapsed = (now - this.startTime) / 1000;
      const rate = this.completed / elapsed;
      const eta = (this.total - this.completed) / rate;
      
      console.log(`📊 Progress: ${this.completed}/${this.total} (${progress}%) | Rate: ${rate.toFixed(1)} users/sec | ETA: ${eta.toFixed(0)}s`);
      this.lastUpdate = now;
    }
  }
  
  finish() {
    const totalTime = (Date.now() - this.startTime) / 1000;
    const avgRate = this.completed / totalTime;
    
    console.log(`\n🎉 Insertion completed!`);
    console.log(`⏱️  Total time: ${totalTime.toFixed(2)} seconds`);
    console.log(`📊 Average rate: ${avgRate.toFixed(2)} users/second`);
    console.log(`✅ Total inserted: ${this.completed} users`);
  }
}

// Process batches concurrently
const processBatches = async (collection, hashedPassword, totalUsers, batchSize, concurrency) => {
  const totalBatches = Math.ceil(totalUsers / batchSize);
  const progress = new ProgressTracker(totalUsers);
  
  console.log(`🔄 Processing ${totalBatches} batches with concurrency ${concurrency}`);
  
  let batchNumber = 0;
  let totalInserted = 0;
  
  // Process batches in chunks to control concurrency
  for (let i = 0; i < totalBatches; i += concurrency) {
    const batchPromises = [];
    
    // Create concurrent batch operations
    for (let j = 0; j < concurrency && (i + j) < totalBatches; j++) {
      const currentBatch = ++batchNumber;
      const isLastBatch = currentBatch === totalBatches;
      const currentBatchSize = isLastBatch ? totalUsers - (currentBatch - 1) * batchSize : batchSize;
      
      const batchPromise = (async () => {
        // Generate users for this batch
        const users = [];
        for (let k = 0; k < currentBatchSize; k++) {
          users.push(await generateUser(hashedPassword));
        }
        
        // Insert batch
        const insertedCount = await insertBatch(collection, users, currentBatch);
        progress.update(insertedCount);
        return insertedCount;
      })();
      
      batchPromises.push(batchPromise);
    }
    
    // Wait for current chunk to complete
    const results = await Promise.all(batchPromises);
    totalInserted += results.reduce((sum, count) => sum + count, 0);
  }
  
  progress.finish();
  return totalInserted;
};

// Get collection statistics
const getCollectionStats = async (db, collectionName) => {
  try {
    const stats = await db.command({ collStats: collectionName });
    
    console.log('\n📈 Collection Statistics:');
    console.log(`- Document count: ${stats.count.toLocaleString()}`);
    console.log(`- Storage size: ${(stats.storageSize / 1024 / 1024).toFixed(2)} MB`);
    console.log(`- Average document size: ${stats.avgObjSize} bytes`);
    console.log(`- Total indexes: ${stats.nindexes}`);
    console.log(`- Index size: ${(stats.totalIndexSize / 1024 / 1024).toFixed(2)} MB`);
  } catch (error) {
    console.log('⚠️  Could not retrieve collection statistics:', error.message);
  }
};

// Main execution function
const main = async () => {
  console.log('🚀 Bulk User Insertion Script');
  console.log('=' .repeat(50));
  console.log(`📊 Configuration:`);
  console.log(`   - Total users: ${CONFIG.totalUsers.toLocaleString()}`);
  console.log(`   - Batch size: ${CONFIG.batchSize}`);
  console.log(`   - Concurrency: ${CONFIG.concurrency}`);
  console.log(`   - Database: ${CONFIG.databaseName}`);
  console.log(`   - Collection: ${CONFIG.collectionName}`);
  console.log('=' .repeat(50));
  
  let client;
  
  try {
    // Connect to MongoDB
    console.log('🔌 Connecting to MongoDB...');
    client = new MongoClient(CONFIG.mongoURI);
    await client.connect();
    
    // Test connection
    await client.db('admin').admin().ping();
    console.log('✅ Connected to MongoDB successfully');
    
    // Get database and collection
    const db = client.db(CONFIG.databaseName);
    const collection = db.collection(CONFIG.collectionName);
    
    // Create indexes
    await createIndexes(collection);
    
    // Hash password once for all users
    console.log('🔐 Hashing default password...');
    const hashedPassword = await hashPassword(CONFIG.password);
    
    // Get initial count
    const initialCount = await collection.countDocuments();
    console.log(`📊 Initial user count: ${initialCount.toLocaleString()}`);
    
    // Process all batches
    console.log('\n🔄 Starting bulk insertion...');
    const insertedCount = await processBatches(
      collection,
      hashedPassword,
      CONFIG.totalUsers,
      CONFIG.batchSize,
      CONFIG.concurrency
    );
    
    // Verify final count
    const finalCount = await collection.countDocuments();
    console.log(`\n✅ Final verification: ${finalCount.toLocaleString()} users in database`);
    console.log(`📈 New users added: ${(finalCount - initialCount).toLocaleString()}`);
    
    // Get collection statistics
    await getCollectionStats(db, CONFIG.collectionName);
    
    console.log('\n🎯 Script completed successfully!');
    console.log(`💡 Note: All users have password '${CONFIG.password}' for testing purposes`);
    
  } catch (error) {
    console.error('❌ Error:', error.message);
    console.error('Stack:', error.stack);
    process.exit(1);
  } finally {
    if (client) {
      await client.close();
      console.log('🔌 MongoDB connection closed');
    }
  }
};

// Handle command line arguments and environment variables
const parseArgs = () => {
  const args = process.argv.slice(2);
  
  for (let i = 0; i < args.length; i++) {
    switch (args[i]) {
      case '--help':
      case '-h':
        console.log(`
Bulk User Insertion Script

Usage: node insert-users.js [options]

Options:
  --users <number>      Number of users to insert (default: 100000)
  --batch <number>      Batch size (default: 1000)
  --concurrency <number> Concurrent operations (default: 10)
  --db <string>         Database name (default: ecommerce)
  --mongo <string>      MongoDB URI (default: mongodb://localhost:27017)
  --password <string>   Default password (default: TestPass123!)
  --help, -h            Show this help message

Environment Variables:
  MONGO_URI            MongoDB connection string
  DB_NAME              Database name
  TOTAL_USERS          Number of users to insert
  BATCH_SIZE           Batch size for insertions
  CONCURRENCY          Number of concurrent operations
  DEFAULT_PASSWORD     Default password for all users

Examples:
  node insert-users.js --users 50000 --batch 500
  TOTAL_USERS=200000 node insert-users.js
  node insert-users.js --mongo mongodb://localhost:27017 --db testdb
        `);
        process.exit(0);
        break;
      case '--users':
        CONFIG.totalUsers = parseInt(args[++i]);
        break;
      case '--batch':
        CONFIG.batchSize = parseInt(args[++i]);
        break;
      case '--concurrency':
        CONFIG.concurrency = parseInt(args[++i]);
        break;
      case '--db':
        CONFIG.databaseName = args[++i];
        break;
      case '--mongo':
        CONFIG.mongoURI = args[++i];
        break;
      case '--password':
        CONFIG.password = args[++i];
        break;
    }
  }
};

// Validate configuration
const validateConfig = () => {
  if (CONFIG.totalUsers <= 0) {
    console.error('❌ Total users must be greater than 0');
    process.exit(1);
  }
  
  if (CONFIG.batchSize <= 0 || CONFIG.batchSize > 10000) {
    console.error('❌ Batch size must be between 1 and 10000');
    process.exit(1);
  }
  
  if (CONFIG.concurrency <= 0 || CONFIG.concurrency > 50) {
    console.error('❌ Concurrency must be between 1 and 50');
    process.exit(1);
  }
};

// Handle process signals for graceful shutdown
process.on('SIGINT', () => {
  console.log('\n⚠️  Received SIGINT, shutting down gracefully...');
  process.exit(0);
});

process.on('SIGTERM', () => {
  console.log('\n⚠️  Received SIGTERM, shutting down gracefully...');
  process.exit(0);
});

// Entry point
if (require.main === module) {
  parseArgs();
  validateConfig();
  main().catch(console.error);
}

module.exports = { main, CONFIG };