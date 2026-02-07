package mongo

import (
	"GoNews/pkg/storage"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Storage struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func New(connStr, dbName, colName string) (*Storage, error) {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(connStr))
	if err != nil {
		return nil, err
	}
	return &Storage{
		client:     client,
		collection: client.Database(dbName).Collection(colName),
	}, nil
}

func (s *Storage) Posts() ([]storage.Post, error) {
	cursor, err := s.collection.Find(context.Background(), bson.D{})
	if err != nil {
		return nil, err
	}
	var posts []storage.Post
	err = cursor.All(context.Background(), &posts)
	return posts, err
}

func (s *Storage) AddPost(p storage.Post) error {
	_, err := s.collection.InsertOne(context.Background(), p)
	return err
}

func (s *Storage) UpdatePost(p storage.Post) error {
	_, err := s.collection.UpdateOne(context.Background(), bson.M{"id": p.ID}, bson.M{"$set": p})
	return err
}

func (s *Storage) DeletePost(p storage.Post) error {
	_, err := s.collection.DeleteOne(context.Background(), bson.M{"id": p.ID})
	return err
}
