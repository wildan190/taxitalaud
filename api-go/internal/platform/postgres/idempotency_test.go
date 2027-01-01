package postgres

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

func TestIdempotencyClaimAndSave(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("siapkan sqlmock: %v", err)
	}
	defer func() { _ = db.Close() }()

	store := NewIdempotencyStore(db)
	ctx := context.Background()

	record := &domain.IdempotencyRecord{
		Key: "key-1", Endpoint: "POST /api/v1/trips", UserID: "user-1", RequestHash: "hash-1",
	}

	// Klaim pertama: satu baris tersisip -> berhasil mengklaim.
	mock.ExpectExec("INSERT INTO idempotency_keys").
		WithArgs("key-1", "POST /api/v1/trips", "user-1", "hash-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	claimed, err := store.Claim(ctx, record)
	if err != nil {
		t.Fatalf("Claim error: %v", err)
	}
	if !claimed {
		t.Fatal("klaim pertama harusnya berhasil")
	}

	// Klaim kedua dengan kunci sama: ON CONFLICT DO NOTHING -> nol baris.
	mock.ExpectExec("INSERT INTO idempotency_keys").
		WithArgs("key-1", "POST /api/v1/trips", "user-1", "hash-1").
		WillReturnResult(sqlmock.NewResult(0, 0))

	claimed, err = store.Claim(ctx, record)
	if err != nil {
		t.Fatalf("Claim error: %v", err)
	}
	if claimed {
		t.Fatal("klaim kedua dengan kunci sama harusnya gagal")
	}

	// Menyimpan hasil pemrosesan agar dapat diputar ulang.
	mock.ExpectExec("UPDATE idempotency_keys").
		WithArgs("key-1", 201, `{"trip_id":"trip-1"}`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := store.Save(ctx, &domain.IdempotencyRecord{
		Key: "key-1", StatusCode: 201, ResponseBody: []byte(`{"trip_id":"trip-1"}`),
	}); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ekspektasi mock belum terpenuhi: %v", err)
	}
}

func TestIdempotencyGetReturnsNilWhenMissing(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("siapkan sqlmock: %v", err)
	}
	defer func() { _ = db.Close() }()

	store := NewIdempotencyStore(db)

	mock.ExpectQuery("SELECT key, endpoint").
		WithArgs("tidak-ada").
		WillReturnRows(sqlmock.NewRows([]string{
			"key", "endpoint", "user_id", "request_hash", "status_code", "response_body", "created_at",
		}))

	record, err := store.Get(context.Background(), "tidak-ada")
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if record != nil {
		t.Fatalf("Get harusnya mengembalikan nil bila kunci tidak ada, dapat %+v", record)
	}
}
