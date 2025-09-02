package main

import (
	"fmt"
	"log"

	"github.com/ashutoshsuthar2020/snapdb/backup"
	"github.com/ashutoshsuthar2020/snapdb/config"
	"github.com/spf13/cobra"
)

var cfgFile string

func main() {
	var rootCmd = &cobra.Command{
		Use:   "snapdb",
		Short: "Universal DB Backup CLI",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Use `snapdb backup` or `snapdb schedule`")
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "config/config.yaml", "Path to config file")

	// Backup command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "backup",
		Short: "Run backups now",
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.LoadConfig(cfgFile)
			if err != nil {
				log.Fatalf("failed to load config: %v", err)
			}
			fmt.Printf("Loaded %d jobs from config \n", len(cfg.Jobs))
			for _, job := range cfg.Jobs {
				fmt.Printf("Testing connection for job: %s (type: %s) ... ", job.Name, job.Type)
				err := backup.TestDBConnection(job)
				if err != nil {
					fmt.Printf("FAILED\n  Error: %v\n", err)
					continue
				}
				fmt.Println("OK")
				// TODO: trigger backup logic per job after successful connection
				fmt.Printf("Starting backup for job: %s ... ", job.Name)
				backup.RunBackup(job)
			}
		},
	})

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
