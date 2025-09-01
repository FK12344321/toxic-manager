package grafana

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func GenerateImage(from int64, to int64, baseUrl string, basePath string) error {
	if current := time.Now().Unix(); current < to {
		time.Sleep(time.Duration(to-current+30) * time.Second)
	}

	url := strings.Replace(baseUrl, "{from}", strconv.FormatInt(from*1000, 10), 1)
	url = strings.Replace(url, "{to}", strconv.FormatInt(to*1000, 10), 1)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	fmt.Println(url)
	req.Header.Add("Authorization", "Bearer xxxxxxxxxxxxxxx")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received non-200 response code: %d", resp.StatusCode)
	}

	file, err := os.Create(basePath + "/img.png")
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write image to file: %w", err)
	}

	return nil
}
