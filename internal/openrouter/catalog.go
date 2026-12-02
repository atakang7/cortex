package openrouter

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	Host = "openrouter.ai"
	API  = "https://" + Host + "/api/v1"
)

// DecodeJSON reads a catalog response. Callers supply their request policy,
// client and optional response size limit.
func DecodeJSON(client *http.Client, request *http.Request, limit int64, target any) error {
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", request.URL, response.Status)
	}
	var body io.Reader = response.Body
	if limit > 0 {
		body = io.LimitReader(body, limit)
	}
	return json.NewDecoder(body).Decode(target)
}
