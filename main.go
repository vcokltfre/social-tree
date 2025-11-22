package main

import (
	"context"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/social-tree/src/api"
	"github.com/vcokltfre/social-tree/src/api/oauth2"
	"github.com/vcokltfre/social-tree/src/data"
	"github.com/vcokltfre/social-tree/src/data/database"
	"github.com/vcokltfre/social-tree/src/id"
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

	count, err := db.CountPosts(context.Background())
	if err != nil {
		logrus.Fatal("Failed to count posts: ", err)
	}

	logrus.Infof("There are %d posts in the database", count)

	if count == 0 {
		logrus.Info("Root post does not exist, creating it")
		if err := db.CreateRootPost(context.Background(), database.CreateRootPostParams{
			ID:      int64(id.Next()),
			Content: "So, this is where it all starts.",
		}); err != nil {
			logrus.Fatal("Failed to create root post: ", err)
		}
		logrus.Info("Root post created")

	}

	if err := api.Start(os.Getenv("BIND_ADDRESS"), db); err != nil {
		logrus.Fatal("Failed to start API server: ", err)
	}
}
