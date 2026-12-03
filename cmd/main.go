package main

import (
	"database/sql"
	"fmt"

	storage "github.com/Pradyumnasavadatti/basic-url-shortner.git/internals"
	"github.com/Pradyumnasavadatti/basic-url-shortner.git/internals/env"
	_ "github.com/lib/pq"
)

func main(){
	cfg := &Config{
		Addr: env.GetEnv("PORT",":8080"),
		DBAddr: env.GetEnv("DB_ADDR","postgres://myuser:mypass@localhost:5432/db"),
	}

	db,err := sql.Open("postgres", "postgres://myuser:mypass@localhost:5432/db")

	if err!=nil{
		fmt.Printf("Error whiling connecting to db %s",err.Error())
	}

	storage := storage.NewStorage(db)

	app := &Application{
		config: cfg,
		storage: storage,
	}

	if err := app.run(app.mux()); err != nil{
		fmt.Printf("Something went wrong : %s\n",err.Error())
	}
}