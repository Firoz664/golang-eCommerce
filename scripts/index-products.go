package main

import (
	"context"
	"fmt"
	"log"

	"golang-ecomm/internal/config"
	"golang-ecomm/internal/database"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"golang-ecomm/internal/services"
	"golang-ecomm/pkg/search"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	fmt.Println("🔍 Bulk Indexing Products to Elasticsearch")
	fmt.Println("=========================================")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to MongoDB
	mongoDB, err := database.NewMongoDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoDB.Close()

	// Connect to Elasticsearch
	esClient, err := search.NewElasticsearchClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Elasticsearch: %v", err)
	}
	defer esClient.Close()

	// Initialize repositories and services
	productRepo := repositories.NewProductRepository(mongoDB.Database)
	searchService := services.NewSearchService(esClient, productRepo)

	ctx := context.Background()

	// Initialize search index
	fmt.Println("📋 Initializing search index...")
	if err := searchService.InitializeIndex(ctx); err != nil {
		log.Fatalf("Failed to initialize index: %v", err)
	}
	fmt.Println("✅ Search index initialized successfully")

	// Get all products from MongoDB
	fmt.Println("📦 Fetching products from MongoDB...")
	filter := bson.M{"is_active": true}
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}})

	products, total, err := productRepo.List(ctx, filter, opts)
	if err != nil {
		log.Fatalf("Failed to fetch products: %v", err)
	}

	if total == 0 {
		fmt.Println("⚠️  No products found to index")
		return
	}

	fmt.Printf("📊 Found %d products to index\n", total)

	// Bulk index products
	batchSize := 100
	indexed := 0
	failed := 0

	for i := 0; i < len(products); i += batchSize {
		end := i + batchSize
		if end > len(products) {
			end = len(products)
		}

		batch := products[i:end]
		fmt.Printf("🔄 Indexing batch %d-%d of %d products...\n", i+1, end, len(products))

		if err := searchService.BulkIndexProducts(ctx, batch); err != nil {
			fmt.Printf("❌ Failed to index batch %d-%d: %v\n", i+1, end, err)
			failed += len(batch)
		} else {
			fmt.Printf("✅ Successfully indexed batch %d-%d\n", i+1, end)
			indexed += len(batch)
		}
	}

	fmt.Println()
	fmt.Println("🎉 Bulk Indexing Complete!")
	fmt.Printf("   📊 Total Products: %d\n", total)
	fmt.Printf("   ✅ Successfully Indexed: %d\n", indexed)
	if failed > 0 {
		fmt.Printf("   ❌ Failed to Index: %d\n", failed)
	}
	fmt.Printf("   📈 Success Rate: %.1f%%\n", float64(indexed)/float64(total)*100)

	if indexed > 0 {
		fmt.Println()
		fmt.Println("🔍 Search is now ready! You can test it with:")
		fmt.Println("   curl 'http://localhost:8090/api/v1/search/products?q=laptop'")
		fmt.Println("   curl 'http://localhost:8090/api/v1/search/autocomplete?q=lap'")
	}
}