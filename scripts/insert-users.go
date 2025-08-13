package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"os"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// User represents the user document structure
type User struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email          string             `bson:"email" json:"email"`
	Password       string             `bson:"password" json:"-"`
	FirstName      string             `bson:"first_name" json:"first_name"`
	LastName       string             `bson:"last_name" json:"last_name"`
	Phone          string             `bson:"phone,omitempty" json:"phone,omitempty"`
	Role           string             `bson:"role" json:"role"`
	IsActive       bool               `bson:"is_active" json:"is_active"`
	EmailVerified  bool               `bson:"email_verified" json:"email_verified"`
	MFAEnabled     bool               `bson:"mfa_enabled" json:"mfa_enabled"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

const (
	// Database configuration
	mongoURI    = "mongodb://localhost:27017"
	databaseName = "ecommerce"
	collectionName = "users"
	
	// Batch configuration
	batchSize = 1000
	totalUsers = 100000
	numWorkers = 10
)

var (
	// Random data pools
	firstNames = []string{
		"Aarav", "Vivaan", "Aditya", "Vihaan", "Arjun", "Sai", "Reyansh", "Ayaan", "Krishna", "Ishaan",
		"Shaurya", "Atharv", "Advik", "Pranav", "Vedant", "Aadhya", "Ananya", "Diya", "Ira", "Pihu",
		"Prisha", "Anvi", "Riya", "Navya", "Myra", "Sara", "Aanya", "Pari", "Kavya", "Alisha",
		"John", "David", "Michael", "James", "Robert", "William", "Richard", "Joseph", "Thomas", "Christopher",
		"Sarah", "Jessica", "Emily", "Ashley", "Amanda", "Stephanie", "Jennifer", "Nicole", "Rachel", "Heather",
	}
	
	lastNames = []string{
		"Sharma", "Verma", "Singh", "Kumar", "Gupta", "Agarwal", "Jain", "Bansal", "Goyal", "Mittal",
		"Patel", "Shah", "Mehta", "Desai", "Modi", "Joshi", "Pandya", "Trivedi", "Vyas", "Dave",
		"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez",
		"Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson", "Thomas", "Taylor", "Moore", "Jackson", "Martin",
	}
	
	domains = []string{
		"gmail.com", "yahoo.com", "hotmail.com", "outlook.com", "icloud.com",
		"protonmail.com", "zoho.com", "yandex.com", "mail.com", "aol.com",
		"fastmail.com", "tutanota.com", "gmx.com", "live.com", "msn.com",
	}
)

// generateRandomString generates a random string of specified length
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[num.Int64()]
	}
	return string(result)
}

// generateRandomEmail generates a unique random email
func generateRandomEmail() string {
	// Generate random username with timestamp to ensure uniqueness
	username := generateRandomString(8)
	timestamp := time.Now().UnixNano() / 1000000 // milliseconds
	domain := domains[randomInt(len(domains))]
	
	return fmt.Sprintf("%s%d@%s", username, timestamp, domain)
}

// generateRandomPhone generates a random phone number
func generateRandomPhone() string {
	return fmt.Sprintf("+91%d", 7000000000+randomInt(2999999999))
}

// randomInt generates a random integer between 0 and max-1
func randomInt(max int) int {
	num, _ := rand.Int(rand.Reader, big.NewInt(int64(max)))
	return int(num.Int64())
}

// hashPassword hashes a password using bcrypt
func hashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// generateUser generates a random user
func generateUser() (*User, error) {
	hashedPassword, err := hashPassword("TestPass123!")
	if err != nil {
		return nil, err
	}
	
	now := time.Now()
	
	user := &User{
		Email:         generateRandomEmail(),
		Password:      hashedPassword,
		FirstName:     firstNames[randomInt(len(firstNames))],
		LastName:      lastNames[randomInt(len(lastNames))],
		Phone:         generateRandomPhone(),
		Role:          "user",
		IsActive:      true,
		EmailVerified: randomInt(100) < 80, // 80% verified
		MFAEnabled:    randomInt(100) < 20, // 20% with MFA
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	
	return user, nil
}

// insertBatch inserts a batch of users into the database
func insertBatch(collection *mongo.Collection, users []interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	opts := options.InsertMany().SetOrdered(false)
	_, err := collection.InsertMany(ctx, users, opts)
	return err
}

// worker processes batches of user insertions
func worker(id int, collection *mongo.Collection, jobs <-chan int, results chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for batchNum := range jobs {
		fmt.Printf("Worker %d: Processing batch %d\n", id, batchNum)
		
		// Generate batch of users
		users := make([]interface{}, batchSize)
		for i := 0; i < batchSize; i++ {
			user, err := generateUser()
			if err != nil {
				results <- fmt.Errorf("worker %d: failed to generate user: %v", id, err)
				return
			}
			users[i] = user
		}
		
		// Insert batch
		if err := insertBatch(collection, users); err != nil {
			results <- fmt.Errorf("worker %d: failed to insert batch %d: %v", id, batchNum, err)
			return
		}
		
		fmt.Printf("Worker %d: Successfully inserted batch %d (%d users)\n", id, batchNum, batchSize)
		results <- nil
	}
}

// createIndexes creates necessary indexes for better performance
func createIndexes(collection *mongo.Collection) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	// Create unique index on email
	emailIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	
	// Create index on created_at for better query performance
	createdAtIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "created_at", Value: -1}},
	}
	
	// Create compound index on role and is_active
	roleActiveIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "role", Value: 1}, {Key: "is_active", Value: 1}},
	}
	
	indexes := []mongo.IndexModel{emailIndex, createdAtIndex, roleActiveIndex}
	
	_, err := collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %v", err)
	}
	
	fmt.Println("Successfully created database indexes")
	return nil
}

// getCollectionStats returns collection statistics
func getCollectionStats(db *mongo.Database) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	var result bson.M
	err := db.RunCommand(ctx, bson.D{{Key: "collStats", Value: collectionName}}).Decode(&result)
	if err != nil {
		log.Printf("Failed to get collection stats: %v", err)
		return
	}
	
	fmt.Printf("\nCollection Statistics:\n")
	fmt.Printf("- Document count: %v\n", result["count"])
	fmt.Printf("- Storage size: %v bytes\n", result["storageSize"])
	fmt.Printf("- Average document size: %v bytes\n", result["avgObjSize"])
	fmt.Printf("- Total indexes: %v\n", result["nindexes"])
	fmt.Printf("- Index size: %v bytes\n", result["totalIndexSize"])
}

func main() {
	fmt.Printf("🚀 Starting bulk user insertion: %d users\n", totalUsers)
	fmt.Printf("📊 Configuration: %d batches of %d users each, %d workers\n", 
		totalUsers/batchSize, batchSize, numWorkers)
	
	startTime := time.Now()
	
	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer client.Disconnect(context.Background())
	
	// Test connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}
	fmt.Println("✅ Connected to MongoDB successfully")
	
	// Get database and collection
	db := client.Database(databaseName)
	collection := db.Collection(collectionName)
	
	// Create indexes
	fmt.Println("📋 Creating database indexes...")
	if err := createIndexes(collection); err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}
	
	// Calculate number of batches
	numBatches := totalUsers / batchSize
	if totalUsers%batchSize != 0 {
		numBatches++
	}
	
	// Create job and result channels
	jobs := make(chan int, numBatches)
	results := make(chan error, numBatches)
	
	// Start workers
	var wg sync.WaitGroup
	fmt.Printf("🔄 Starting %d workers...\n", numWorkers)
	
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, collection, jobs, results, &wg)
	}
	
	// Send jobs
	go func() {
		for j := 1; j <= numBatches; j++ {
			jobs <- j
		}
		close(jobs)
	}()
	
	// Collect results
	go func() {
		wg.Wait()
		close(results)
	}()
	
	// Process results
	successCount := 0
	errorCount := 0
	
	for err := range results {
		if err != nil {
			log.Printf("❌ Error: %v", err)
			errorCount++
		} else {
			successCount++
		}
	}
	
	duration := time.Since(startTime)
	
	fmt.Printf("\n🎉 Bulk insertion completed!\n")
	fmt.Printf("⏱️  Total time: %v\n", duration)
	fmt.Printf("✅ Successful batches: %d\n", successCount)
	fmt.Printf("❌ Failed batches: %d\n", errorCount)
	fmt.Printf("📊 Insertion rate: %.2f users/second\n", float64(totalUsers)/duration.Seconds())
	
	if errorCount > 0 {
		fmt.Printf("⚠️  Warning: %d batches failed. Check logs for details.\n", errorCount)
	}
	
	// Get final collection statistics
	getCollectionStats(db)
	
	// Verify final count
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	count, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Failed to count documents: %v", err)
	} else {
		fmt.Printf("\n✅ Final verification: %d users in database\n", count)
	}
	
	fmt.Println("\n🎯 Script completed successfully!")
	fmt.Println("💡 Note: All users have password 'TestPass123!' for testing purposes")
}