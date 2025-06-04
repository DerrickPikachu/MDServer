package dataform

import "go.mongodb.org/mongo-driver/bson/primitive"

type UploadMdForm struct {
	Filename string `json:"filename" form:"filename" bson:"filename"`
	Content  []byte `json:"content" form:"content" bson:"content"`
}

type MdNameForm struct {
	Id       primitive.ObjectID `json:"_id" form:"_id" bson:"_id"`
	Filename string             `json:"filename" form:"filename" bson:"filename"`
}

type ReturnMdForm struct {
	Id       primitive.ObjectID `json:"_id" form:"_id" bson:"_id"`
	Filename string             `json:"filename" form:"filename" bson:"filename"`
	Content  []byte             `json:"content" form:"content" bson:"content"`
}
