package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	// "io"
)

// ParseBody reads the request body and decodes JSON into x
func ParseBody(r *http.Request, x interface{}) {
	// older way of parsing the incoming json request
	// body, err := io.ReadAll(r.Body)
	// if err == nil {
	// 	if err := json.Unmarshal(body, x); err != nil {
	// 		return
	// 	}
	// }

	// latest way to use Decoder
	err := json.NewDecoder(r.Body).Decode(x)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}
}
