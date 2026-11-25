package api

import (
	"net/http"

	"collectionmanager/internal/schema"
)

func (a *api) list(_ *http.Request) (int, any, error) {
	return 200, schema.Collections(), nil
}
