package library

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBookLifecycle(t *testing.T) {
	store := NewStore(func() time.Time { return time.Date(2026, time.August, 16, 10, 0, 0, 0, time.UTC) })

	book, err := store.CreateBook(CreateBookInput{Title: "  Dune ", Author: " Frank Herbert ", ISBN: "9780441172719"})
	if err != nil {
		t.Fatalf("CreateBook() error = %v", err)
	}
	if book.Title != "Dune" || !book.Available {
		t.Fatalf("CreateBook() = %+v", book)
	}

	updated, err := store.UpdateBook(book.ID, UpdateBookInput{Title: "Dune Messiah", Author: "Frank Herbert", ISBN: "9780593098233"})
	if err != nil {
		t.Fatalf("UpdateBook() error = %v", err)
	}
	if updated.Title != "Dune Messiah" {
		t.Fatalf("UpdateBook() title = %q", updated.Title)
	}

	loan, err := store.BorrowBook(context.Background(), book.ID, BorrowBookInput{Borrower: "Ada"})
	if err != nil {
		t.Fatalf("BorrowBook() error = %v", err)
	}
	if loan.BookID != book.ID {
		t.Fatalf("BorrowBook() = %+v", loan)
	}

	if _, err := store.BorrowBook(context.Background(), book.ID, BorrowBookInput{Borrower: "Grace"}); err != ErrBookUnavailable {
		t.Fatalf("second BorrowBook() error = %v, want %v", err, ErrBookUnavailable)
	}

	returned, err := store.ReturnLoan(loan.ID)
	if err != nil {
		t.Fatalf("ReturnLoan() error = %v", err)
	}
	if returned.ReturnedAt == nil {
		t.Fatal("ReturnLoan() did not record a return time")
	}

	available, err := store.GetBook(book.ID)
	if err != nil {
		t.Fatalf("GetBook() error = %v", err)
	}
	if !available.Available {
		t.Fatal("book should be available after return")
	}
}

func TestCreateBookValidation(t *testing.T) {
	store := NewStore(time.Now)
	if _, err := store.CreateBook(CreateBookInput{Title: "", Author: "Writer"}); err == nil {
		t.Fatal("CreateBook() accepted an empty title")
	}
	if _, err := store.CreateBook(CreateBookInput{Title: "Title", Author: ""}); err == nil {
		t.Fatal("CreateBook() accepted an empty author")
	}
}

func TestAPIWorkflow(t *testing.T) {
	api := NewAPI(NewStore(time.Now))
	handler := api.Handler()

	created := performJSONRequest(t, handler, http.MethodPost, "/books", CreateBookInput{Title: "The Left Hand of Darkness", Author: "Ursula K. Le Guin"})
	if created.Code != http.StatusCreated {
		t.Fatalf("POST /books status = %d, body = %s", created.Code, created.Body.String())
	}

	var book Book
	decodeResponse(t, created, &book)
	borrowed := performJSONRequest(t, handler, http.MethodPost, "/books/"+book.ID+"/borrow", BorrowBookInput{Borrower: "Lin"})
	if borrowed.Code != http.StatusCreated {
		t.Fatalf("POST /books/{id}/borrow status = %d, body = %s", borrowed.Code, borrowed.Body.String())
	}

	var loan Loan
	decodeResponse(t, borrowed, &loan)
	returned := performJSONRequest(t, handler, http.MethodPost, "/loans/"+loan.ID+"/return", nil)
	if returned.Code != http.StatusOK {
		t.Fatalf("POST /loans/{id}/return status = %d, body = %s", returned.Code, returned.Body.String())
	}

	listed := performJSONRequest(t, handler, http.MethodGet, "/books", nil)
	if listed.Code != http.StatusOK {
		t.Fatalf("GET /books status = %d", listed.Code)
	}
	var books []Book
	decodeResponse(t, listed, &books)
	if len(books) != 1 || !books[0].Available {
		t.Fatalf("GET /books = %+v", books)
	}
}

func TestAPIRejectsInvalidJSON(t *testing.T) {
	api := NewAPI(NewStore(time.Now))
	request := httptest.NewRequest(http.MethodPost, "/books", bytes.NewBufferString(`{"title":`))
	response := httptest.NewRecorder()

	api.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST /books status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func performJSONRequest(t *testing.T, handler http.Handler, method string, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
	}

	request := httptest.NewRequest(method, path, bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func decodeResponse(t *testing.T, response *httptest.ResponseRecorder, destination any) {
	t.Helper()
	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		t.Fatalf("response decode error = %v; body = %s", err, response.Body.String())
	}
}
