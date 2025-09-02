package backup

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"time"
)

type PostgresBackup struct {
	DB       *sql.DB
	Storage  *LocalStorage
	Host     string
	Port     int
	User     string
	Database string
}

// Run executes the backup process for PostgreSQL.
func (p *PostgresBackup) Run(user, password, dbname, host string, port int) {
    fmt.Println("Running PostgreSQL backup...")
    fileName := fmt.Sprintf("%s/pg_backup-%d.sql", p.Storage.Path, time.Now().Unix())

    // Prepare pg_dump command with proper flags
    cmd := exec.Command("pg_dump",
        "-h", host,
        "-p", fmt.Sprintf("%d", port),
        "-U", user,
        "-d", dbname,
    )

    // Pass password via environment variable
    cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", password))

    outFile, err := os.Create(fileName)
    if err != nil {
        fmt.Printf("Failed to create backup file: %v\n", err)
        return
    }
    defer outFile.Close()

    cmd.Stdout = outFile

    if err := cmd.Run(); err != nil {
        fmt.Printf("pg_dump failed: %v\n", err)
        return
    }
    fmt.Printf("PostgreSQL backup completed: %s\n", fileName)
}


// DBDSN returns the PostgreSQL DSN string.
func (p *PostgresBackup) DBDSN() string {
	// This is a placeholder; in real use, pass the correct DSN or use env vars
	return fmt.Sprintf("host=%s port=%d user=%s dbname=%s sslmode=disable",
		p.Host, p.Port, p.User, p.Database)
}
