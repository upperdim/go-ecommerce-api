package main

import (
	"database/sql"
	"fmt"
	"log"
	"upperdim/ecom/cmd/api"
	"upperdim/ecom/config"
	"upperdim/ecom/db"

	"github.com/go-sql-driver/mysql"
)

func main() {
	log.Println("Configuring...")
	db, err := db.NewMySQLStorage(mysql.Config{
		User:                 config.Envs.DBUser,
		Passwd:               config.Envs.DBPassword,
		Addr:                 config.Envs.DBaddress,
		DBName:               config.Envs.DBName,
		Net:                  "tcp",
		AllowNativePasswords: true,
		ParseTime:            true,
	})
	if err != nil {
		log.Fatal(err)
	}
	connectStorage(db)
	
	server := api.NewApiServer(fmt.Sprintf(":%s", config.Envs.Port), db)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

func connectStorage(db *sql.DB) {
	log.Println("DB: Conecting...")
	err := db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("DB: Successfully conected.")
}
