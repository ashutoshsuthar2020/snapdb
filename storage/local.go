package storage

import (
	"fmt"
	"os"
	"os/exec"
	"time"
	"github.com/ashutoshsuthar2020/snapdb/config"
	"compress/gzip"
	"io"
)

type LocalStorage struct {
	Path string
}

func (s *LocalStorage) Backup(job config.JobConfig) error {
       fileName := fmt.Sprintf("%s-%s.sql", job.Name, time.Now().Format("20060102T150405"))
       gzFileName := fileName + ".gz"
       cmd := exec.Command("pg_dump",
	       "-h", job.Connection.Host,
	       "-p", fmt.Sprintf("%d", job.Connection.Port),
	       "-U", job.Connection.User,
	       job.Connection.Database,
       )
       outFile, err := os.Create(fileName)
       if err != nil {
	       return err
       }
       defer outFile.Close()
       cmd.Stdout = outFile
       if err := cmd.Run(); err != nil {
	       return err
       }
       // Compress the backup file
       if err := compressGzip(fileName, gzFileName); err != nil {
	       return err
       }
       os.Remove(fileName)
       return nil
}

// compressGzip compresses a file to gzip format
func compressGzip(src, dst string) error {
       in, err := os.Open(src)
       if err != nil {
	       return err
       }
       defer in.Close()
       out, err := os.Create(dst)
       if err != nil {
	       return err
       }
       defer out.Close()
       gw := gzip.NewWriter(out)
       defer gw.Close()
       _, err = io.Copy(gw, in)
       return err
}