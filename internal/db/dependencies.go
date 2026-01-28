package db

import (
	"context"
	"time"

	"github.com/Anant430/microservices/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UpdateDependency either updates or inserts a dependency entry
func UpdateDependency(ctx context.Context, db *mongo.Database, domain string, statusCode int) error {
	coll := db.Collection("unique_dependencies")

	now := time.Now()
	filter := bson.M{"domain": domain}
	update := bson.M{
		"$setOnInsert": bson.M{
			"first_seen": now,
		},
		"$set": bson.M{
			"last_seen": now,
		},
		"$inc": bson.M{
			"request_count": 1,
		},
		"$push": bson.M{
			"status_samples": statusCode,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := coll.UpdateOne(ctx, filter, update, opts)
	return err
}

// GetAllDependencies returns a list of all unique dependencies
func GetAllDependencies(ctx context.Context, db *mongo.Database) ([]model.UniqueDependency, error) {
	coll := db.Collection("unique_dependencies")

	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []model.UniqueDependency
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}
