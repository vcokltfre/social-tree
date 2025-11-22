package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/social-tree/src/data"
)

func init() {
	godotenv.Load()

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
}

func main() {
	db, err := data.Connect(os.Getenv("DATABASE_URI"))
	if err != nil {
		logrus.Fatal("failed to connect to database: ", err)
	}
	defer db.Conn.Close()
}
