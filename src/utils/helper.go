package utils

import "go.mongodb.org/mongo-driver/bson"

func ToBson(data interface{}) bson.M {
	marshaled, _ := bson.Marshal(data)
	var raw_bson bson.M
	bson.Unmarshal(marshaled, &raw_bson)
	return raw_bson
}
