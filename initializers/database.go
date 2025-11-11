package initializers

import (
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"log"
)

var DB *gorm.DB


func ConnectDB(){
	var err error
	dsn := "sqlserver://sa:MyStrongPass123@localhost?database=GoCRUD&instance=SQLEXPRESS&encrypt=disable"
	DB,err = gorm.Open(sqlserver.Open(dsn),&gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:",err)
	}
	log.Println("DataBase connected successfully")
}