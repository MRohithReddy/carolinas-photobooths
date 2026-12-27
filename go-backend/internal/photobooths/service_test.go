package photobooths

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGetCustomers_InitialEmptySlice(t *testing.T) {
	svc := NewService()

	got := svc.GetCustomers()
	if got == nil {
		t.Fatal("expected non-nil empty slice, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("expected 0 customers, got %d", len(got))
	}
}

func TestCreateCustomer_AssignsSequentialIDs(t *testing.T) {
	svc := NewService()

	inputs := []Customer{
		{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"},
		{Name: "Bob", Email: "bob@example.com", Phone: "555-0102"},
		{Name: "Carol", Email: "carol@example.com", Phone: "555-0103"},
	}

	for i, in := range inputs {
		got, err := svc.CreateCustomer(in)
		if err != nil {
			t.Fatalf("customer %d: unexpected error: %v", i, err)
		}
		wantID := i + 1
		if got.ID != wantID {
			t.Errorf("customer %d: expected ID %d, got %d", i, wantID, got.ID)
		}
		if got.Name != in.Name || got.Email != in.Email || got.Phone != in.Phone {
			t.Errorf("customer %d: expected fields %+v, got %+v", i, in, got)
		}
	}

	all := svc.GetCustomers()
	if len(all) != len(inputs) {
		t.Fatalf("expected %d customers, got %d", len(inputs), len(all))
	}
	for i, c := range all {
		if c.ID != i+1 || c.Name != inputs[i].Name {
			t.Errorf("stored customer %d: expected ID %d and Name %q, got %+v", i, i+1, inputs[i].Name, c)
		}
	}
}

func TestCreateCustomer_OverwritesClientSuppliedID(t *testing.T) {
	svc := NewService()

	first, err := svc.CreateCustomer(Customer{
		ID:    99,
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "555-0101",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first.ID != 1 {
		t.Fatalf("expected ID 1, got %d", first.ID)
	}

	second, err := svc.CreateCustomer(Customer{
		ID:    500,
		Name:  "Bob",
		Email: "bob@example.com",
		Phone: "555-0102",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if second.ID != 2 {
		t.Fatalf("expected ID 2, got %d", second.ID)
	}
}

func TestCreateCustomer_RejectsDuplicateEmailAndPhone(t *testing.T) {
	svc := NewService()
	if _, err := svc.CreateCustomer(Customer{
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "555-0101",
	}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	tests := []struct {
		name    string
		input   Customer
		wantErr error
	}{
		{
			name:    "exact duplicate email",
			input:   Customer{Name: "Bob", Email: "alice@example.com", Phone: "555-0102"},
			wantErr: ErrDuplicateEmail,
		},
		{
			name:    "case-insensitive duplicate email",
			input:   Customer{Name: "Bob", Email: "ALICE@EXAMPLE.COM", Phone: "555-0102"},
			wantErr: ErrDuplicateEmail,
		},
		{
			name:    "duplicate phone",
			input:   Customer{Name: "Bob", Email: "bob@example.com", Phone: "555-0101"},
			wantErr: ErrDuplicatePhone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.CreateCustomer(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v (customer: %+v)", tc.wantErr, err, got)
			}
			if got != (Customer{}) {
				t.Fatalf("expected zero Customer, got %+v", got)
			}
		})
	}

	if len(svc.GetCustomers()) != 1 {
		t.Fatalf("expected only original customer to be stored, got %d", len(svc.GetCustomers()))
	}
}

func TestCreateCustomer_AllowedAfterPreviousOwnerDeleted(t *testing.T) {
	svc := NewService()
	if _, err := svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if !svc.DeleteCustomer(1) {
		t.Fatal("expected delete to succeed")
	}

	got, err := svc.CreateCustomer(Customer{Name: "Alice 2", Email: "alice@example.com", Phone: "555-0101"})
	if err != nil {
		t.Fatalf("expected recreate after delete to succeed, got %v", err)
	}
	if got.ID != 2 {
		t.Fatalf("expected ID 2, got %d", got.ID)
	}
}

func TestGetCustomers_ReturnsDefensiveCopy(t *testing.T) {
	svc := NewService()
	if _, err := svc.CreateCustomer(Customer{
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "555-0101",
	}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	snapshot := svc.GetCustomers()
	snapshot[0].Name = "Mutated"

	fresh := svc.GetCustomers()
	if fresh[0].Name != "Alice" {
		t.Fatalf("expected internal state to remain %q, got %q", "Alice", fresh[0].Name)
	}
}

func TestUpdateCustomer_Existing(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})
	svc.CreateCustomer(Customer{Name: "Bob", Email: "bob@example.com", Phone: "555-0102"})

	got, err := svc.UpdateCustomer(2, Customer{
		ID:    999,
		Name:  "Robert",
		Email: "robert@example.com",
		Phone: "555-9999",
	})
	if err != nil {
		t.Fatalf("expected update to succeed, got %v", err)
	}
	if got.ID != 2 || got.Name != "Robert" || got.Email != "robert@example.com" || got.Phone != "555-9999" {
		t.Fatalf("unexpected updated customer: %+v", got)
	}

	all := svc.GetCustomers()
	if len(all) != 2 {
		t.Fatalf("expected 2 customers, got %d", len(all))
	}
	if all[0].Name != "Alice" {
		t.Errorf("expected first customer unchanged, got %+v", all[0])
	}
	if all[1] != got {
		t.Errorf("expected stored customer %+v, got %+v", got, all[1])
	}
}

func TestUpdateCustomer_KeepingOwnEmailAndPhoneAllowed(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})

	got, err := svc.UpdateCustomer(1, Customer{
		Name:  "Alice Smith",
		Email: "ALICE@EXAMPLE.COM",
		Phone: "555-0101",
	})
	if err != nil {
		t.Fatalf("expected self-update keeping own email/phone to succeed, got %v", err)
	}
	if got.Name != "Alice Smith" || got.Email != "ALICE@EXAMPLE.COM" || got.Phone != "555-0101" {
		t.Fatalf("unexpected updated customer: %+v", got)
	}
}

func TestUpdateCustomer_RejectsDuplicateEmailAndPhone(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})
	svc.CreateCustomer(Customer{Name: "Bob", Email: "bob@example.com", Phone: "555-0102"})

	tests := []struct {
		name    string
		input   Customer
		wantErr error
	}{
		{
			name:    "exact duplicate email of another customer",
			input:   Customer{Name: "Bob", Email: "alice@example.com", Phone: "555-0102"},
			wantErr: ErrDuplicateEmail,
		},
		{
			name:    "case-insensitive duplicate email of another customer",
			input:   Customer{Name: "Bob", Email: "Alice@Example.com", Phone: "555-0102"},
			wantErr: ErrDuplicateEmail,
		},
		{
			name:    "duplicate phone of another customer",
			input:   Customer{Name: "Bob", Email: "bob@example.com", Phone: "555-0101"},
			wantErr: ErrDuplicatePhone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.UpdateCustomer(2, tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v (customer: %+v)", tc.wantErr, err, got)
			}
		})
	}

	all := svc.GetCustomers()
	if all[1].Email != "bob@example.com" || all[1].Phone != "555-0102" {
		t.Fatalf("expected Bob to remain unchanged, got %+v", all[1])
	}
}

func TestUpdateCustomer_NotFoundTakesPrecedenceOverDuplicate(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})

	got, err := svc.UpdateCustomer(99, Customer{Name: "Ghost", Email: "alice@example.com", Phone: "555-0101"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected %v, got %v (customer: %+v)", ErrNotFound, err, got)
	}
	if got != (Customer{}) {
		t.Fatalf("expected zero Customer, got %+v", got)
	}
}

func TestDeleteCustomer_ExistingAndPreservesOrder(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})
	svc.CreateCustomer(Customer{Name: "Bob", Email: "bob@example.com", Phone: "555-0102"})
	svc.CreateCustomer(Customer{Name: "Carol", Email: "carol@example.com", Phone: "555-0103"})

	if !svc.DeleteCustomer(2) {
		t.Fatal("expected delete to return true")
	}

	all := svc.GetCustomers()
	if len(all) != 2 {
		t.Fatalf("expected 2 customers after delete, got %d", len(all))
	}
	if all[0].ID != 1 || all[1].ID != 3 {
		t.Fatalf("expected remaining IDs [1, 3], got [%d, %d]", all[0].ID, all[1].ID)
	}

	// Verify next created customer does not reuse deleted ID.
	created, err := svc.CreateCustomer(Customer{Name: "Dan", Email: "dan@example.com", Phone: "555-0104"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID != 4 {
		t.Fatalf("expected ID 4, got %d", created.ID)
	}
}

func TestDeleteCustomer_NotFound(t *testing.T) {
	svc := NewService()
	svc.CreateCustomer(Customer{Name: "Alice", Email: "alice@example.com", Phone: "555-0101"})

	if svc.DeleteCustomer(99) {
		t.Fatal("expected delete to return false for missing ID")
	}
	if len(svc.GetCustomers()) != 1 {
		t.Fatal("expected existing customer to remain")
	}
}

func TestService_Concurrency(t *testing.T) {
	svc := NewService()
	const goroutines = 50

	var wg sync.WaitGroup
	wg.Add(goroutines * 2)

	for i := 0; i < goroutines; i++ {
		n := i
		go func() {
			defer wg.Done()
			if _, err := svc.CreateCustomer(Customer{
				Name:  "User",
				Email: fmt.Sprintf("user%d@example.com", n),
				Phone: fmt.Sprintf("555-%04d", n),
			}); err != nil {
				t.Errorf("goroutine %d: unexpected error: %v", n, err)
			}
		}()
		go func() {
			defer wg.Done()
			_ = svc.GetCustomers()
		}()
	}

	wg.Wait()

	all := svc.GetCustomers()
	if len(all) != goroutines {
		t.Fatalf("expected %d customers, got %d", goroutines, len(all))
	}

	seen := make(map[int]bool, goroutines)
	for _, c := range all {
		if seen[c.ID] {
			t.Fatalf("duplicate ID found: %d", c.ID)
		}
		seen[c.ID] = true
	}
}

func TestService_ConcurrencyRejectsDuplicates(t *testing.T) {
	svc := NewService()
	const goroutines = 20

	var succeeded atomic.Int32
	var rejected atomic.Int32
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			_, err := svc.CreateCustomer(Customer{
				Name:  "Same",
				Email: "same@example.com",
				Phone: "555-9999",
			})
			if err == nil {
				succeeded.Add(1)
			} else if errors.Is(err, ErrDuplicateEmail) {
				rejected.Add(1)
			} else {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}

	wg.Wait()

	if succeeded.Load() != 1 || rejected.Load() != goroutines-1 {
		t.Fatalf("expected 1 success and %d rejections, got %d and %d", goroutines-1, succeeded.Load(), rejected.Load())
	}
}

func TestService_ConcurrencyUpdateAndDelete(t *testing.T) {
	svc := NewService()
	const count = 30
	for i := 0; i < count; i++ {
		if _, err := svc.CreateCustomer(Customer{
			Name:  "Init",
			Email: fmt.Sprintf("init%d@example.com", i),
			Phone: fmt.Sprintf("555-0%03d", i),
		}); err != nil {
			t.Fatalf("setup failed: %v", err)
		}
	}

	var wg sync.WaitGroup
	wg.Add(count * 2)
	for i := 1; i <= count; i++ {
		id := i
		go func() {
			defer wg.Done()
			svc.UpdateCustomer(id, Customer{
				Name:  "Updated",
				Email: fmt.Sprintf("updated%d@example.com", id),
				Phone: fmt.Sprintf("555-1%03d", id),
			})
		}()
		go func() {
			defer wg.Done()
			svc.DeleteCustomer(id)
		}()
	}
	wg.Wait()

	if got := len(svc.GetCustomers()); got != 0 {
		t.Fatalf("expected 0 remaining customers, got %d", got)
	}
}
