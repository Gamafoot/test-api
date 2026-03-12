package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	pkgerr "github.com/pkg/errors"
)

func errorReponse(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	w.Write([]byte(message))
}

func jsonResponse(w http.ResponseWriter, status int, data any) error {
	content, err := json.Marshal(data)
	if err != nil {
		return pkgerr.WithStack(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(content)))
	w.WriteHeader(status)
	w.Write([]byte(content))
	return nil
}
