package database

type ConfigTableSchema struct {
	PK         string `dynamo:"pk,hash"`
	PackValues []int  `dynamo:"packValues"`
}
