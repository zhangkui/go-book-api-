package library

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"sync"
	"time"
)

type Clock func() time.Time

type Store struct {
	mu    sync.RWMutex
	now   Clock
	books map[string]*Book
	loans []Loan
}

func NewStore(clock Clock) *Store {
	return &Store{
		now:   clock,
		books: make(map[string]*Book),
		loans: make([]Loan, 0),
	}
}

func (store *Store) CreateBook(input CreateBookInput) (Book, error) {
	if err := validateBookInput(input.Title, input.Author); err != nil {
		return Book{}, err
	}

	now := store.now().UTC()
	book := Book{
		ID:        newID(),
		Title:     strings.TrimSpace(input.Title),
		Author:    strings.TrimSpace(input.Author),
		ISBN:      strings.TrimSpace(input.ISBN),
		Available: true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	store.books[book.ID] = &book
	return book, nil
}

func (store *Store) GetBook(id string) (*Book, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	book, ok := store.books[id]
	if !ok {
		return nil, ErrNotFound
	}
	return book, nil
}

func (store *Store) ListBooks() []Book {
	store.mu.RLock()
	defer store.mu.RUnlock()

	books := make([]Book, 0, len(store.books))
	for _, book := range store.books {
		books = append(books, *book)
	}
	sort.Slice(books, func(left, right int) bool {
		return books[left].CreatedAt.Before(books[right].CreatedAt)
	})
	return books
}

func (store *Store) UpdateBook(id string, input UpdateBookInput) (Book, error) {
	if err := validateBookInput(input.Title, input.Author); err != nil {
		return Book{}, err
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	book, ok := store.books[id]
	if !ok {
		return Book{}, ErrNotFound
	}
	book.Title = strings.TrimSpace(input.Title)
	book.Author = strings.TrimSpace(input.Author)
	book.ISBN = strings.TrimSpace(input.ISBN)
	book.UpdatedAt = store.now().UTC()
	return *book, nil
}

func (store *Store) DeleteBook(id string) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	if _, ok := store.books[id]; !ok {
		return ErrNotFound
	}
	delete(store.books, id)
	return nil
}

func (store *Store) BorrowBook(ctx context.Context, bookID string, input BorrowBookInput) (Loan, error) {
	borrower := strings.TrimSpace(input.Borrower)
	if borrower == "" {
		return Loan{}, validationError("borrower is required")
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	book, ok := store.books[bookID]
	if !ok {
		return Loan{}, ErrNotFound
	}
	if !book.Available {
		return Loan{}, ErrBookUnavailable
	}

	now := store.now().UTC()
	loan := Loan{
		ID:         newID(),
		BookID:     book.ID,
		Borrower:   borrower,
		BorrowedAt: now,
	}
	book.Available = false
	book.UpdatedAt = now
	store.loans = append(store.loans, loan)
	return loan, nil
}

func (store *Store) ReturnLoan(id string) (Loan, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	for index := range store.loans {
		loan := &store.loans[index]
		if loan.ID != id {
			continue
		}
		if loan.ReturnedAt != nil {
			return Loan{}, ErrLoanReturned
		}

		now := store.now().UTC()
		loan.ReturnedAt = &now
		if book, ok := store.books[loan.BookID]; ok {
			book.Available = true
			book.UpdatedAt = now
		}
		return *loan, nil
	}

	return Loan{}, ErrNotFound
}

func (store *Store) ListLoans() []Loan {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.loans
}

func validateBookInput(title string, author string) error {
	if strings.TrimSpace(title) == "" {
		return validationError("title is required")
	}
	if strings.TrimSpace(author) == "" {
		return validationError("author is required")
	}
	return nil
}

func newID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return hex.EncodeToString([]byte(time.Now().UTC().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(bytes)
}

type validationError string

func (err validationError) Error() string {
	return string(err)
}
