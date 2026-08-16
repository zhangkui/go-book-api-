package library

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type API struct {
	store *Store
}

func NewAPI(store *Store) *API {
	return &API{store: store}
}

func (api *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", api.health)
	mux.HandleFunc("/books", api.books)
	mux.HandleFunc("/books/", api.bookByID)
	mux.HandleFunc("/loans", api.loans)
	mux.HandleFunc("/loans/", api.loanByID)
	return logging(mux)
}

func (api *API) health(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}

func (api *API) books(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, http.StatusOK, api.store.ListBooks())
	case http.MethodPost:
		api.createBook(writer, request)
	default:
		methodNotAllowed(writer)
	}
}

func (api *API) bookByID(writer http.ResponseWriter, request *http.Request) {
	parts := strings.Split(strings.TrimPrefix(request.URL.Path, "/books/"), "/")
	if len(parts) == 1 && parts[0] != "" {
		switch request.Method {
		case http.MethodGet:
			api.getBook(writer, parts[0])
		case http.MethodPut:
			api.updateBook(writer, request, parts[0])
		case http.MethodDelete:
			api.deleteBook(writer, parts[0])
		default:
			methodNotAllowed(writer)
		}
		return
	}
	if len(parts) == 2 && parts[0] != "" && parts[1] == "borrow" && request.Method == http.MethodPost {
		api.borrowBook(writer, request, parts[0])
		return
	}
	http.NotFound(writer, request)
}

func (api *API) loans(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	writeJSON(writer, http.StatusOK, api.store.ListLoans())
}

func (api *API) loanByID(writer http.ResponseWriter, request *http.Request) {
	parts := strings.Split(strings.TrimPrefix(request.URL.Path, "/loans/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] != "return" || request.Method != http.MethodPost {
		http.NotFound(writer, request)
		return
	}
	api.returnLoan(writer, parts[0])
}

func (api *API) createBook(writer http.ResponseWriter, request *http.Request) {
	var input CreateBookInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}

	book, err := api.store.CreateBook(input)
	if err != nil {
		writeStoreError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, book)
}

func (api *API) getBook(writer http.ResponseWriter, id string) {
	book, err := api.store.GetBook(id)
	if err != nil {
		writeStoreError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, book)
}

func (api *API) updateBook(writer http.ResponseWriter, request *http.Request, id string) {
	var input UpdateBookInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}

	book, err := api.store.UpdateBook(id, input)
	if err != nil {
		writeStoreError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, book)
}

func (api *API) deleteBook(writer http.ResponseWriter, id string) {
	if err := api.store.DeleteBook(id); err != nil {
		writeStoreError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (api *API) borrowBook(writer http.ResponseWriter, request *http.Request, id string) {
	var input BorrowBookInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}

	loan, err := api.store.BorrowBook(request.Context(), id, input)
	if err != nil {
		writeStoreError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, loan)
}

func (api *API) returnLoan(writer http.ResponseWriter, id string) {
	loan, err := api.store.ReturnLoan(id)
	if err != nil {
		writeStoreError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, loan)
}

func decodeJSON(request *http.Request, destination any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return validationError("invalid JSON request body")
	}
	if decoder.More() {
		return validationError("request body must contain one JSON value")
	}
	return nil
}

func writeStoreError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(writer, http.StatusNotFound, err)
	case errors.Is(err, ErrBookUnavailable), errors.Is(err, ErrLoanReturned):
		writeError(writer, http.StatusConflict, err)
	default:
		writeError(writer, http.StatusBadRequest, err)
	}
}

func writeError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, map[string]string{"error": err.Error()})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func methodNotAllowed(writer http.ResponseWriter) {
	writeError(writer, http.StatusMethodNotAllowed, validationError("method not allowed"))
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.TrimSpace(request.URL.Path) == "" {
			writeError(writer, http.StatusBadRequest, validationError("request path is required"))
			return
		}
		next.ServeHTTP(writer, request)
	})
}
