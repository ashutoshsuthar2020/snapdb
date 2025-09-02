package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashutoshsuthar2020/snapdb/config"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Supported DB types
const (
	DBPostgres = "postgres"
	DBMySQL    = "mysql"
	DBMongo    = "mongodb"
)

// LocalStorage represents a local storage backend for backups.
type LocalStorage struct {
	Path string
}

// Backup implementations for each DB are now in their own files.

// TestDBConnection tests the DB connection for the given job config.
func TestDBConnection(job config.JobConfig) error {
	// Only test connection, do not log or time here
	switch job.Type {
	case DBPostgres:
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			job.Connection.Host, job.Connection.Port, job.Connection.User, job.Connection.Password, job.Connection.Database)
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			return fmt.Errorf("postgres open error: %w", err)
		}
		defer db.Close()
		if err := db.Ping(); err != nil {
			return fmt.Errorf("postgres ping error: %w", err)
		}
		return nil
	case DBMySQL:
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
			job.Connection.User, job.Connection.Password, job.Connection.Host, job.Connection.Port, job.Connection.Database)
		db, err := sql.Open("mysql", dsn)
		if err != nil {
			return fmt.Errorf("MySQL open error: %w", err)
		}
		defer db.Close()
		if err := db.Ping(); err != nil {
			return fmt.Errorf("MySQL ping error: %w", err)
		}
		return nil
	case DBMongo:
		uri := fmt.Sprintf("mongodb://%s:%d", job.Connection.Host, job.Connection.Port)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
		if err != nil {
			return fmt.Errorf("MongoDB connect error: %w", err)
		}
		defer client.Disconnect(ctx)
		if err := client.Ping(ctx, nil); err != nil {
			return fmt.Errorf("MongoDB ping error: %w", err)
		}
		return nil
	default:
		return errors.New("unsupported database type: " + job.Type)
	}
}

func RunBackup(job config.JobConfig) {
	var status string
	switch job.Type {
	case DBPostgres:
		// Implement PostgreSQL backup logic
		dsn := fmt.Sprintf("host=%s port=%d user=%s dbname=%s sslmode=disable",
			job.Connection.Host, job.Connection.Port, job.Connection.User, job.Connection.Database)
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			fmt.Printf("Failed to open Postgres DB: %v\n", err)
			return
		}
		defer db.Close()
		storage := &LocalStorage{Path: job.Storage.Path}
		backupData := &PostgresBackup{DB: db, Storage: storage}
		backupData.Run(
			job.Connection.User,
			job.Connection.Password,
			job.Connection.Database,
			job.Connection.Host,
			job.Connection.Port,
		)
		status = "completed"
	case DBMySQL:
		// Implement MySQL backup logic
		dsn := fmt.Sprintf("%s:@tcp(%s:%d)/%s",
			job.Connection.User, job.Connection.Host, job.Connection.Port, job.Connection.Database)
		db, err := sql.Open("mysql", dsn)
		if err != nil {
			fmt.Printf("Failed to open MySQL DB: %v\n", err)
			return
		}
		defer db.Close()
		storage := &LocalStorage{Path: job.Storage.Path}
		backupData := &MySQLBackup{DB: db, Storage: storage}
		backupData.Run(
			job.Connection.User,
			job.Connection.Password,
			job.Connection.Database,
			job.Connection.Host,
			job.Connection.Port,
		)
		status = "completed"
	case DBMongo:
		// Implement MongoDB backup logic
		uri := fmt.Sprintf("mongodb://%s:%d", job.Connection.Host, job.Connection.Port)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
		if err != nil {
			fmt.Printf("Failed to connect to MongoDB: %v\n", err)
			return
		}
		defer client.Disconnect(ctx)
		storage := &LocalStorage{Path: job.Storage.Path}
		backupData := &MongoBackup{Client: client, Storage: storage}
		backupData.Run()
		status = "completed"
	default:
		status = "failed"
		errMsg := fmt.Sprintf("unsupported database type: %s", job.Type)
		start := time.Now()
		elapsed := time.Since(start)
		fmt.Printf("%s\n", errMsg)
		fmt.Printf("Backup for job: %s (type: %s) finished with status: %s, time taken: %s, error: %s\n", job.Name, job.Type, status, elapsed, errMsg)
	}
}
