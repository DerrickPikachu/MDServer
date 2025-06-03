package repository

import (
	"context"
	"fmt"
	"os"
	"pikachin/markdown/dataform"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository interface {
	Upload(*dataform.UploadMdForm) (primitive.ObjectID, error)
}

type MdRepository struct {
	client *mongo.Client
	md     *mongo.Collection
}

func NewMdRepository() *MdRepository {
	mongo_uri, ok := os.LookupEnv("MONGO_URI")
	if !ok {
		panic("MONGO_URI not set")
	} else {
		fmt.Println(" - Mongo URI:\t", mongo_uri)
	}
	db, ok := os.LookupEnv("MONGO_DB")
	if !ok {
		panic("MONGO_DB not set")
	} else {
		fmt.Println(" - Mongo DB:\t", db)
	}

	client_opt := options.Client().ApplyURI(mongo_uri)
	client, err := mongo.Connect(context.TODO(), client_opt)
	if err != nil {
		panic(err)
	}

	err = client.Ping(context.TODO(), nil)
	if err != nil {
		panic(err)
	}

	return &MdRepository{
		client: client,
		md:     client.Database(db).Collection("Markdown"),
	}
}

func (repository *MdRepository) Upload(form *dataform.UploadMdForm) (primitive.ObjectID, error) {
	insert_result, err := repository.md.InsertOne(context.TODO(), form)
	return insert_result.InsertedID.(primitive.ObjectID), err
}
