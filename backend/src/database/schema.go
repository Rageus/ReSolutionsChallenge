package database

type ConfigTableSchema struct {
	PK        string `dynamo:"pk,hash"`
	PackValue []int  `dynamo:"packValues"`
}
