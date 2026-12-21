package nethttp

import (
	"errors"
	"log"
	"net/http"
	"strconv"
)

type ContactsAPI struct {
	store ContactStore
}

func NewContactsAPI(store ContactStore) *ContactsAPI {
	return &ContactsAPI{store: store}
}

func (a *ContactsAPI) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", HealthHandler)
	mux.HandleFunc("GET /contacts", a.list)
	mux.HandleFunc("POST /contacts", a.create)
	mux.HandleFunc("GET /contacts/{id}", a.get)
	mux.HandleFunc("PUT /contacts/{id}", a.update)
	mux.HandleFunc("DELETE /contacts/{id}", a.delete)
	return mux
}

func NewHandler(store ContactStore, logger *log.Logger) http.Handler {
	return Chain(NewContactsAPI(store).Routes(), Logging(logger), Recover(logger))
}

func pathID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		return 0, errors.New("id pozitif bir sayı olmalı")
	}
	return id, nil
}

func (a *ContactsAPI) list(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.store.List())
}

func (a *ContactsAPI) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	c, err := a.store.Get(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (a *ContactsAPI) create(w http.ResponseWriter, r *http.Request) {
	var in ContactInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	c := a.store.Create(in)
	w.Header().Set("Location", "/contacts/"+strconv.Itoa(c.ID))
	writeJSON(w, http.StatusCreated, c)
}

func (a *ContactsAPI) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var in ContactInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	c, err := a.store.Update(id, in)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (a *ContactsAPI) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := a.store.Delete(id); errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
