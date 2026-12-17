package depotclient

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Client struct {
	depotURL string
}

func New(url string) *Client {
	return &Client{
		depotURL: url,
	}
}

func (dc *Client) GetFile(fn string) ([]byte, error) {
	if fn == ".DS_Store" {
		return nil, fmt.Errorf("fuck DS_Store")
	}

	depotResp, err := http.Get(fmt.Sprintf("%s/file?fn=%s", dc.depotURL, fn))

	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("Connection to depot failed")
	}

	var fb []byte
	fb, err = io.ReadAll(depotResp.Body)

	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("Failed reading depot response")
	}

	return fb, nil
}

func (dc *Client) GetGalleryNameList() ([]string, error) {
	depotResp, err := http.Get(fmt.Sprintf("%s/folder?fn=gallery", dc.depotURL))

	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("Connection to depot failed")
	}

	buf := make([]byte, depotResp.ContentLength)
	buf, err = io.ReadAll(depotResp.Body)

	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("Failed reading depot response 1")
	}

	var fns []string
	err = json.Unmarshal(buf, &fns)

	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("Failed reading depot response 2")
	}

	return fns, nil
}
