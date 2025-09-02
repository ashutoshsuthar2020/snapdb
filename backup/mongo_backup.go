package backup

import (
	"fmt"
	"os/exec"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoBackup struct {
	Client  *mongo.Client
	Storage *LocalStorage
}

// Run executes the backup process for MongoDB.
func (m *MongoBackup) Run() {
	fmt.Println("Running MongoDB backup...")
	// Use mongodump to create a backup directory
	outDir := fmt.Sprintf("%s/mongo_backup", m.Storage.Path)
	cmd := exec.Command("mongodump", "--out", outDir)
	if err := cmd.Run(); err != nil {
		fmt.Printf("mongodump failed: %v\n", err)
		return
	}
	fmt.Printf("MongoDB backup completed: %s\n", outDir)
}
