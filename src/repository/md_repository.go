package repository

import (
	"context"
	"fmt"
	"log"
	"os"
	"pikachin/markdown/dataform"
	"pikachin/markdown/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository interface {
	Upload(*dataform.UploadMdForm) (primitive.ObjectID, error)
	ListAllMd() ([]dataform.MdNameForm, error)
	PaginateFindMd(int, int) ([]dataform.MdNameForm, error)
	FindMd(*dataform.QueryMdForm) ([]dataform.ReturnMdForm, error)
	SearchMd(string) ([]dataform.MdNameForm, error)
	SearchMdWithPage(string, int) ([]dataform.MdNameForm, error)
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

func (repository *MdRepository) ListAllMd() ([]dataform.MdNameForm, error) {
	pipeline := mongo.Pipeline{
		{{"$project", bson.D{
			{"_id", 1},
			{"filename", 1},
		}}},
	}

	cursor, err := repository.md.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}

	var results []dataform.MdNameForm
	if err = cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (repository *MdRepository) PaginateFindMd(page int, page_len int) ([]dataform.MdNameForm, error) {
	log.Printf("%d %d\n", page, page_len)
	pipeline := mongo.Pipeline{
		{{"$skip", (page) * page_len}},
		{{"$limit", page_len}},
		{{"$project", bson.D{
			{"_id", 1},
			{"filename", 1},
		}}},
	}

	cursor, err := repository.md.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}

	var results []dataform.MdNameForm
	if err = cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (repository *MdRepository) FindMd(query *dataform.QueryMdForm) ([]dataform.ReturnMdForm, error) {
	filter := utils.ToBson(query)
	var md_files []dataform.ReturnMdForm
	// err := repository.md.FindOne(context.TODO(), filter).Decode(&md_file)
	cursor, err := repository.md.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}

	if err = cursor.All(context.TODO(), &md_files); err != nil {
		return nil, err
	}
	return md_files, err
}

func (repository *MdRepository) SearchMd(query_text string) ([]dataform.MdNameForm, error) {
	pipeline := mongo.Pipeline{
		{{"$match", bson.D{
			{"filename", bson.D{
				{"$regex", query_text},
				{"$options", "i"},
			}},
		}}},
		{{"$project", bson.D{
			{"_id", 1},
			{"filename", 1},
		}}},
	}
	cursor, err := repository.md.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}

	var results []dataform.MdNameForm
	if err = cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (repository *MdRepository) SearchMdWithPage(query_text string, page int) ([]dataform.MdNameForm, error) {
	pipeline := mongo.Pipeline{
		{{"$match", bson.D{
			{"filename", bson.D{
				{"$regex", query_text},
				{"$options", "i"},
			}},
		}}},
		{{"$skip", (page) * utils.GetConfig().GetPageSize()}},
		{{"$limit", utils.GetConfig().GetPageSize()}},
		{{"$project", bson.D{
			{"_id", 1},
			{"filename", 1},
		}}},
	}
	cursor, err := repository.md.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}

	var results []dataform.MdNameForm
	if err = cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	return results, nil
}
