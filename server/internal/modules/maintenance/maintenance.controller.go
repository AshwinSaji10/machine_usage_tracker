package maintenance

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"collectionmanager/internal/evidence"
	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/schema"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type controller struct {
	store    *store.Store
	evidence *evidence.Store
}

func (c *controller) meters(r *http.Request, u store.Identity) (int, any, error) {
	rows, err := c.store.Meters(r.Context(), u)
	return 200, rows, err
}

func (c *controller) recordService(r *http.Request, u store.Identity) (int, any, error) {
	if err := r.ParseMultipartForm(evidence.MaxImageBytes * schema.MaxServiceImages); err != nil {
		return 0, nil, httpapi.Error(400, "Invalid multipart form.")
	}
	machineHex := strings.TrimSpace(r.FormValue("machineId"))
	machine, err := bson.ObjectIDFromHex(machineHex)
	if err != nil {
		return 0, nil, httpapi.Error(400, "Invalid machine ID.")
	}
	notes := r.FormValue("notes")
	var files []*multipart.FileHeader
	if r.MultipartForm != nil {
		files = r.MultipartForm.File["images"]
	}
	if len(files) > schema.MaxServiceImages {
		return 0, nil, httpapi.Error(400, "At most 6 service images are allowed.")
	}
	if len(files) > 0 && (c.evidence == nil || !c.evidence.Enabled()) {
		return 0, nil, httpapi.Error(503, "Image evidence storage is not configured.")
	}

	serviceID := bson.NewObjectID()
	var imageURLs []string
	for i, header := range files {
		if header.Size > evidence.MaxImageBytes {
			return 0, nil, httpapi.Error(400, "Each image must be at most 2 MB.")
		}
		file, err := header.Open()
		if err != nil {
			return 0, nil, err
		}
		data, err := io.ReadAll(io.LimitReader(file, evidence.MaxImageBytes+1))
		file.Close()
		if err != nil {
			return 0, nil, err
		}
		if len(data) > evidence.MaxImageBytes {
			return 0, nil, httpapi.Error(400, "Each image must be at most 2 MB.")
		}
		contentType := header.Header.Get("Content-Type")
		if contentType == "" {
			contentType = http.DetectContentType(data)
		}
		mediaType, _, _ := mime.ParseMediaType(contentType)
		if !strings.HasPrefix(mediaType, "image/") {
			return 0, nil, httpapi.Error(400, "Evidence files must be images.")
		}
		key := fmt.Sprintf("maintenance/%s/%s/%d.jpg", machine.Hex(), serviceID.Hex(), i)
		url, err := c.evidence.Put(r.Context(), key, "image/jpeg", bytes.NewReader(data))
		if err != nil {
			return 0, nil, err
		}
		imageURLs = append(imageURLs, url)
	}

	entry, err := c.store.Service(r.Context(), u, serviceID, machine, notes, imageURLs)
	return 201, entry, err
}

func (c *controller) serviceHistory(r *http.Request, u store.Identity) (int, any, error) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		return 0, nil, httpapi.Error(400, "Invalid machine ID.")
	}
	rows, err := c.store.ServiceHistory(r.Context(), u, id)
	return 200, rows, err
}

func (c *controller) myServiceHistory(r *http.Request, u store.Identity) (int, any, error) {
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return 0, nil, httpapi.Error(400, "Invalid page.")
		}
		page = n
	}
	rows, err := c.store.MyServiceHistory(r.Context(), u, page)
	return 200, rows, err
}
