package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/social-tree/src/api"
	"github.com/vcokltfre/social-tree/src/api/oauth2"
	"github.com/vcokltfre/social-tree/src/data"
)

func init() {
	godotenv.Load()

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
}

func main() {
	oauth2.Setup(os.Getenv("OAUTH2_CLIENT_ID"), os.Getenv("OAUTH2_CLIENT_SECRET"))

	db, err := data.Connect(os.Getenv("DATABASE_URI"))
	if err != nil {
		logrus.Fatal("Failed to connect to database: ", err)
	}
	defer db.Conn.Close()

	logrus.Info("Connected to database")

	if err := api.Start(os.Getenv("BIND_ADDRESS"), db); err != nil {
		logrus.Fatal("Failed to start API server: ", err)
	}
}
