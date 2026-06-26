package db

import (
	"context"
	// "log"
	"time"

	"github.com/Anant430/microservices/internal/model"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoStore holds DB client and collection handles
type MongoStore struct {
	Client   *mongo.Client
	LogsColl *mongo.Collection
	DepsColl *mongo.Collection
}

// InsertTrafficLog inserts a traffic log entry
func (m *MongoStore) InsertTrafficLog(ctx context.Context, entry model.TrafficLog) error {
	_, err := m.LogsColl.InsertOne(ctx, entry)
	return err
}

// QueryTrafficLogs queries traffic logs by URL
func (m *MongoStore) QueryTrafficLogs(ctx context.Context, url string) ([]model.TrafficLog, error) {
	filter := map[string]string{"url": url}
	cursor, err := m.LogsColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	var logs []model.TrafficLog
	if err = cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

// UpdateDependency updates a service dependency
func (m *MongoStore) UpdateDependency(ctx context.Context, domain string, statusCode int) error {
	filter := map[string]string{"domain": domain}
	update := map[string]interface{}{
		"$set": map[string]interface{}{
			"last_status": statusCode,
			"updated_at":  time.Now(),
		},
	}
	_, err := m.DepsColl.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	return err
}

// GetAllDependencies retrieves all service dependencies
func (m *MongoStore) GetAllDependencies(ctx context.Context) ([]model.Dependency, error) {
	cursor, err := m.DepsColl.Find(ctx, map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	var deps []model.Dependency
	if err = cursor.All(ctx, &deps); err != nil {
		return nil, err
	}
	return deps, nil
}

// NewMongoClient connects to MongoDB and returns a MongoStore
func NewMongoClient() (MongoStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017") // Adjust URI as needed
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return MongoStore{}, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return MongoStore{}, err
	}

	db := client.Database("traffic_monitor")
	return MongoStore{
		Client:   client,
		LogsColl: db.Collection("traffic_logs"),
		DepsColl: db.Collection("unique_dependencies"),
	}, nil
}
