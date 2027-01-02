package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/tepuhq/idp/backend/internal/site"
)

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Step    string `json:"step,omitempty"`
}

// stepMessages explains a failed step to the user.
var stepMessages = map[string]string{
	"inspect": "Could not read the state of the site. Send the same request again.",
	"bucket":  "Could not create or delete the bucket. Send the same request again to resume.",
	"index":   "Could not upload the index page. Send the same request again to resume.",
	"website": "Could not enable the website. Send the same request again to resume.",
	"files":   "Could not delete the files. Send the same request again to resume.",
}

// writeError converts a workflow error to a response. The original error of a
// server failure goes only to the log.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, body := describeError(err)
	if status >= http.StatusInternalServerError {
		log.Printf("%s %s failed: %v", r.Method, r.URL.Path, err)
	}
	writeJSON(w, status, errorResponse{Error: body})
}

func describeError(err error) (int, errorBody) {
	var stepErr *site.StepError

	switch {
	case errors.Is(err, site.ErrInvalid):
		return http.StatusBadRequest, errorBody{Code: "invalid_request", Message: err.Error()}
	case errors.Is(err, site.ErrNotFound):
		return http.StatusNotFound, errorBody{Code: "not_found", Message: "The site does not exist."}
	case errors.Is(err, site.ErrAlreadyExists):
		return http.StatusConflict, errorBody{Code: "already_exists", Message: "The site already exists."}
	case errors.Is(err, site.ErrNotManaged):
		return http.StatusConflict, errorBody{Code: "not_managed", Message: "The bucket of this site exists, but was not created by Tepu."}
	case errors.As(err, &stepErr):
		message, ok := stepMessages[stepErr.Step]
		if !ok {
			message = "An operation failed. Send the same request again."
		}
		return http.StatusBadGateway, errorBody{Code: "step_failed", Message: message, Step: stepErr.Step}
	default:
		return http.StatusInternalServerError, errorBody{Code: "internal_error", Message: "An unexpected error happened in Tepu."}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}
