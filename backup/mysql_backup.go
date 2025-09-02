package backup

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"time"
)

type MySQLBackup struct {
	DB      *sql.DB
	Storage *LocalStorage
}

// Run executes the backup process for MySQL.
func (m *MySQLBackup) Run(user, password, dbname, host string, port int) {
	fmt.Println("Running MySQL backup...")
	fileName := fmt.Sprintf("%s/mysql_backup-%d.sql", m.Storage.Path, time.Now().Unix())
	cmd := exec.Command("mysqldump",
		fmt.Sprintf("--user=%s", user),
		fmt.Sprintf("--password=%s", password),
		fmt.Sprintf("--host=%s", host),
		fmt.Sprintf("--port=%d", port),
		"--protocol=TCP",
		dbname)
	outFile, err := os.Create(fileName)
	if err != nil {
		fmt.Printf("Failed to create backup file: %v\n", err)
		return
	}
	defer outFile.Close()
	cmd.Stdout = outFile
	if err := cmd.Run(); err != nil {
		fmt.Printf("mysqldump failed: %v\n", err)
		return
	}
	fmt.Printf("MySQL backup completed: %s\n", fileName)
}
