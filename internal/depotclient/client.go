package depotclient

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Client struct {
	depotURL       string
	depotSignature string
}

func New(url, signature string) (*Client, error) {
	if url == "" || signature == "" {
		return nil, fmt.Errorf("Invalid depot configs")
	}

	return &Client{
		depotURL:       url,
		depotSignature: signature,
	}, nil
}

func (dc *Client) sendDepotRequest(fn, reqType string) (resp *http.Response, err error) {
	client := &http.Client{}

	reqPath := fmt.Sprintf("%s/%s?fn=%s", dc.depotURL, reqType, fn)
	req, err := http.NewRequest("GET", reqPath, nil)

	if err != nil {
		return nil, fmt.Errorf("Failed to build request")
	}

	req.Header.Add("x-api-key", dc.depotSignature)
	return client.Do(req)
}

func (dc *Client) GetFile(fn string) ([]byte, error) {
	if fn == ".DS_Store" {
		return nil, fmt.Errorf("fuck DS_Store")
	}

	depotResp, err := dc.sendDepotRequest(fn, "file")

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
	depotResp, err := dc.sendDepotRequest("gallery", "folder")

	if err != nil || depotResp.StatusCode != http.StatusOK {
		log.Println(err, depotResp.StatusCode)
		return nil, fmt.Errorf("Connection to depot failed")
	}

	var buf []byte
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
