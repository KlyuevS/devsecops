package main

import (
	"go-news/pkg/api"
	"go-news/pkg/storage"
	"go-news/pkg/storage/memdb"
	"net/http"
)

type server struct {
	db  storage.Interface
	api *api.API
}

func main() {
	var srv server

	db := memdb.New()
	/*db2, err := postgres.New("postgres://postgres:postgres@server.domain/posts")
	if err != nil {
		log.Fatal(err)
	}
	db3, err := mongo.New("mongodb://server.domain:port/")
	if err != nil {
		log.Fatal(err)
	}
	_, _, _ = db, db2, db3*/

	srv.db = db
	srv.api = api.New(srv.db)
	http.ListenAndServe(":8080", srv.api.Router())
}
