package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	mongoURI       = "mongodb://192.168.1.101:27017"
	databaseName   = "x5db"
	collectionName = "optionsIntra"
	batchSize      = 1000
	pauseDuration  = 2 * time.Second
)

var (
	month   int
	year    int
	dryRun  bool
	logFile *os.File
)

func main() {
	// Parse command line flags
	flag.IntVar(&month, "month", 0, "Month to delete (1-12)")
	flag.IntVar(&year, "year", 0, "Year to delete (e.g., 2024)")
	flag.BoolVar(&dryRun, "dryrun", false, "Dry run mode - show what would be deleted without actually deleting")
	flag.Parse()

	// Validate inputs
	if month < 1 || month > 12 {
		log.Fatal("Error: month must be between 1 and 12")
	}
	if year < 2000 || year > 2100 {
		log.Fatal("Error: year must be a valid year")
	}

	// Setup logging
	if err := setupLogging(); err != nil {
		log.Fatalf("Failed to setup logging: %v", err)
	}
	defer logFile.Close()

	logMessage(fmt.Sprintf("Starting intradelete utility"))
	logMessage(fmt.Sprintf("Target: %04d-%02d", year, month))
	logMessage(fmt.Sprintf("Dry run: %v", dryRun))
	logMessage(fmt.Sprintf("Batch size: %d, Pause: %v", batchSize, pauseDuration))

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		logMessage(fmt.Sprintf("Failed to connect to MongoDB: %v", err))
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	logMessage("Connected to MongoDB successfully")

	// Get collection
	collection := client.Database(databaseName).Collection(collectionName)

	// Build date range filter
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0) // First day of next month

	filter := bson.D{
		{Key: "systemtime", Value: bson.D{
			{Key: "$gte", Value: startDate},
			{Key: "$lt", Value: endDate},
		}},
	}

	logMessage(fmt.Sprintf("Date range: %s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02")))

	// Count total documents to delete
	totalCount, err := collection.CountDocuments(context.Background(), filter)
	if err != nil {
		logMessage(fmt.Sprintf("Failed to count documents: %v", err))
		log.Fatal(err)
	}

	logMessage(fmt.Sprintf("Found %d documents to delete", totalCount))

	if totalCount == 0 {
		logMessage("No documents found. Exiting.")
		return
	}

	if dryRun {
		logMessage("DRY RUN MODE - No documents will be deleted")
		logMessage(fmt.Sprintf("Would delete %d documents in batches of %d", totalCount, batchSize))
		return
	}

	// Confirm deletion
	fmt.Printf("\n⚠️  WARNING: About to delete %d documents from %s.%s\n", totalCount, databaseName, collectionName)
	fmt.Printf("   Date range: %s to %s\n", startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	fmt.Print("\nContinue? (yes/no): ")
	var response string
	fmt.Scanln(&response)
	if response != "yes" {
		logMessage("User cancelled operation")
		fmt.Println("Operation cancelled")
		return
	}

	// Start batch deletion
	logMessage("Starting batch deletion...")
	deletedTotal := int64(0)
	batchNum := 0

	for deletedTotal < totalCount {
		batchNum++
		batchStart := time.Now()

		// Find IDs of documents to delete in this batch
		findOpts := options.Find().
			SetLimit(int64(batchSize)).
			SetProjection(bson.D{{Key: "_id", Value: 1}})

		cursor, err := collection.Find(context.Background(), filter, findOpts)
		if err != nil {
			logMessage(fmt.Sprintf("Error finding batch %d: %v", batchNum, err))
			log.Printf("Error finding batch %d: %v\n", batchNum, err)
			break
		}

		// Collect document IDs
		var docs []bson.M
		if err = cursor.All(context.Background(), &docs); err != nil {
			logMessage(fmt.Sprintf("Error reading batch %d: %v", batchNum, err))
			cursor.Close(context.Background())
			break
		}
		cursor.Close(context.Background())

		// If no documents found, we're done
		if len(docs) == 0 {
			logMessage("No more documents to delete")
			break
		}

		// Extract IDs
		ids := make([]interface{}, len(docs))
		for i, doc := range docs {
			ids[i] = doc["_id"]
		}

		// Delete this batch by IDs
		deleteFilter := bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids}}}}
		result, err := collection.DeleteMany(context.Background(), deleteFilter)
		if err != nil {
			logMessage(fmt.Sprintf("Error deleting batch %d: %v", batchNum, err))
			log.Printf("Error deleting batch %d: %v\n", batchNum, err)
			break
		}

		deletedTotal += result.DeletedCount
		batchDuration := time.Since(batchStart)

		progress := float64(deletedTotal) / float64(totalCount) * 100
		logMessage(fmt.Sprintf("Batch %d: Deleted %d documents in %v (Total: %d/%d, %.1f%%)",
			batchNum, result.DeletedCount, batchDuration, deletedTotal, totalCount, progress))

		fmt.Printf("Batch %d: Deleted %d documents (Total: %d/%d, %.1f%%) - took %v\n",
			batchNum, result.DeletedCount, deletedTotal, totalCount, progress, batchDuration)

		// If we deleted fewer than batchSize, we're done
		if result.DeletedCount < int64(batchSize) {
			break
		}

		// Pause between batches (except for the last batch)
		if deletedTotal < totalCount {
			logMessage(fmt.Sprintf("Pausing for %v to allow MongoDB housekeeping...", pauseDuration))
			time.Sleep(pauseDuration)
		}
	}

	logMessage(fmt.Sprintf("Deletion complete! Total deleted: %d documents in %d batches", deletedTotal, batchNum))
	fmt.Printf("\n✓ Deletion complete! Total deleted: %d documents in %d batches\n", deletedTotal, batchNum)
}

func setupLogging() error {
	// Create log filename with timestamp
	timestamp := time.Now().Format("20060102-150405")
	logFileName := fmt.Sprintf("intradelete-%s.log", timestamp)

	var err error
	logFile, err = os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	// Set log output to both file and stdout
	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	return nil
}

func logMessage(message string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	logLine := fmt.Sprintf("%s - %s", timestamp, message)
	log.Println(message)
	fmt.Println(logLine)
}
