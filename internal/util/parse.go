package util

import (
	"net/http"
	"strconv"
)

func ParseID(r *http.Request) (int, error) {
	id := r.PathValue("id")
	return strconv.Atoi(id)
}
