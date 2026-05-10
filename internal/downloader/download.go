package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func Download(url string, output string) error {
	fmt.Println("Downloading template...")

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(output)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)

	return err
}