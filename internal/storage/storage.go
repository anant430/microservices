package storage

import (
    "context"
    "log"
    "time"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"

    "github.com/Anant430/microservices/internal/model"
)

var (
    DB               *mongo.Database
    trafficLogsColl  *mongo.Collection
    uniqueDepsColl   *mongo.Collection
)

func InitMongo(uri string) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
    if err != nil {
        log.Fatal("Mongo connection failed:", err)
    }

    DB = client.Database("sniffer")
    trafficLogsColl = DB.Collection("traffic_logs")
    uniqueDepsColl = DB.Collection("unique_dependencies")

    createIndexes()
}

func createIndexes() {
    indexModel := []mongo.IndexModel{
        {Keys: bson.D{{Key: "url", Value: 1}}},
        {Keys: bson.D{{Key: "status_code", Value: 1}}},
        {Keys: bson.D{{Key: "timestamp", Value: 1}}},
    }
    _, err := trafficLogsColl.Indexes().CreateMany(context.Background(), indexModel)
    if err != nil {
        log.Println("Failed to create indexes:", err)
    }
}

func InsertTrafficLog(log model.TrafficLog) error {
    _, err := trafficLogsColl.InsertOne(context.Background(), log)
    return err
}

func QueryLogs(filter bson.M) ([]model.TrafficLog, error) {
    cursor, err := trafficLogsColl.Find(context.Background(), filter)
    if err != nil {
        return nil, err
    }
    var results []model.TrafficLog
    if err = cursor.All(context.Background(), &results); err != nil {
        return nil, err
    }
    return results, nil
}
